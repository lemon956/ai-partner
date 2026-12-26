package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata" // Keep scheduled reminders working without OS timezone files.

	"github.com/joho/godotenv"
	"partner/backend/internal/companion"
)

// run 统一编排进程生命周期。独立的密码处理命令不依赖数据库或模型服务，先分派再初始化服务。
func run() error {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "hash-admin-password":
			return hashAdminPassword()
		case "set-admin":
			return errors.New("请在 .env 或 partner.yaml 配置管理员账号和密码，重启服务后生效")
		}
	}
	// 先加载部署环境，再解析配置文件。这里确定的监听地址和数据库连接将在整个进程内使用。
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return errors.New("无法解析 .env 配置文件")
	}
	config, err := companion.LoadDeploymentConfig(companion.ConfigPathFromEnv())
	if err != nil {
		return err
	}
	// 未设置个人令牌时检查实际监听范围，避免无意中把个人接口暴露到局域网。
	if config.AccessToken == "" {
		host, _, err := net.SplitHostPort(config.ListenAddr)
		if err != nil || (host != "localhost" && !net.ParseIP(host).IsLoopback()) {
			return errors.New("非回环地址必须设置 PARTNER_ACCESS_TOKEN")
		}
	}
	// 限制连接与迁移阶段的等待时间，打开数据库后取消启动上下文，不把这段时限带进业务请求。
	startup, startupCancel := context.WithTimeout(context.Background(), 15*time.Second)
	store, err := companion.OpenStoreWithPassword(startup, config.DatabaseURL, config.DatabasePassword)
	startupCancel()
	if err != nil {
		return err
	}
	defer store.Close()
	initialSettings, err := store.Settings(context.Background())
	if err != nil {
		return err
	}
	manager, err := companion.NewConfigManager(config.ConfigFile, initialSettings, config)
	if err != nil {
		return err
	}
	syncCtx, cancelSync := context.WithTimeout(context.Background(), 15*time.Second)
	err = manager.SyncAdminAccount(syncCtx, store)
	cancelSync()
	if err != nil {
		return err
	}
	provider := companion.NewCompatibleProvider()
	fileSettings, err := manager.Settings(context.Background())
	if err != nil {
		return err
	}
	// 文件中的模型设置提供初始化来源，模型目录一旦建立，后续启动应保留管理页面已保存的选择。
	if err := store.BootstrapCatalog(context.Background(), fileSettings); err != nil {
		return err
	}
	if preset := os.Getenv("PARTNER_INITIAL_MODEL_PRESET"); preset != "" {
		applied, err := store.ApplyInitialModelPreset(context.Background(), preset)
		if err != nil {
			return err
		}
		slog.Info("Initial model preset checked", "preset", preset, "applied", applied)
	}
	provider.ResolveSecret = manager.ResolveSecret
	app := companion.NewServer(store, provider, config)
	app.Manager = manager
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	workerCtx, stopWorker := context.WithCancel(context.Background())
	workerDone := make(chan struct{})
	toolDone := make(chan struct{})
	tasksDone := make(chan struct{})
	pricingDone := make(chan struct{})
	retentionDone := make(chan struct{})
	// 后台任务共用取消信号，各自关闭完成通道。停机时要等它们释放数据库连接再关闭存储。
	go func() { defer close(retentionDone); store.RunUsageRetention(workerCtx) }()
	go func() { defer close(pricingDone); app.RunPricing(workerCtx) }()
	go func() { defer close(tasksDone); provider.RunModelTasks(workerCtx) }()
	go func() { defer close(toolDone); (&companion.ToolWorker{Store: store, Manager: manager}).Run(workerCtx) }()
	go func() {
		defer close(workerDone)
		(&companion.MemoryWorker{Store: store, Provider: provider, Manager: manager}).Run(workerCtx)
	}()
	// 聊天和语音可能长时间保持连接，读取请求头的超时和空闲连接的超时分别控制。
	server := &http.Server{Addr: config.ListenAddr, Handler: app, ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 90 * time.Second}
	failed := make(chan error, 1)
	go func() { failed <- server.ListenAndServe() }()
	slog.Info("Partner backend started", "address", config.ListenAddr, "database", "PostgreSQL + pgvector")
	// 正常退出信号与监听失败都可能结束服务，后者还需把启动错误交给主函数报告。
	select {
	case <-ctx.Done():
	case err = <-failed:
		if errors.Is(err, http.ErrServerClosed) {
			err = nil
		}
	}
	// 先停止后台调度，再让业务请求和 HTTP 连接在共同的清理时限内退出。
	// 等待所有完成通道后返回，由前面登记的延迟调用关闭数据库。
	stopWorker()
	cleanup, finish := context.WithTimeout(context.Background(), 10*time.Second)
	defer finish()
	_ = app.Shutdown(cleanup)
	if shutdownErr := server.Shutdown(cleanup); shutdownErr != nil {
		_ = server.Close()
	}
	<-workerDone
	<-toolDone
	<-tasksDone
	<-pricingDone
	<-retentionDone
	return err
}

func main() {
	if len(os.Args) == 2 && os.Args[1] == "--check-runtime" {
		if err := checkRuntime(); err != nil {
			slog.Error("Runtime check failed", "reason", err)
			os.Exit(1)
		}
		return
	}
	if err := run(); err != nil {
		slog.Error("Partner backend stopped", "reason", err)
		os.Exit(1)
	}
}
