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

func run() error {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "hash-admin-password":
			return hashAdminPassword()
		case "set-admin":
			return errors.New("请在 .env 或 partner.yaml 配置管理员账号和密码，重启服务后生效")
		}
	}
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return errors.New("无法解析 .env 配置文件")
	}
	config, err := companion.LoadDeploymentConfig(companion.ConfigPathFromEnv())
	if err != nil {
		return err
	}
	if config.AccessToken == "" {
		host, _, err := net.SplitHostPort(config.ListenAddr)
		if err != nil || (host != "localhost" && !net.ParseIP(host).IsLoopback()) {
			return errors.New("非回环地址必须设置 PARTNER_ACCESS_TOKEN")
		}
	}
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
	go func() { defer close(retentionDone); store.RunUsageRetention(workerCtx) }()
	go func() { defer close(pricingDone); app.RunPricing(workerCtx) }()
	go func() { defer close(tasksDone); provider.RunModelTasks(workerCtx) }()
	go func() { defer close(toolDone); (&companion.ToolWorker{Store: store, Manager: manager}).Run(workerCtx) }()
	go func() {
		defer close(workerDone)
		(&companion.MemoryWorker{Store: store, Provider: provider, Manager: manager}).Run(workerCtx)
	}()
	server := &http.Server{Addr: config.ListenAddr, Handler: app, ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 90 * time.Second}
	failed := make(chan error, 1)
	go func() { failed <- server.ListenAndServe() }()
	slog.Info("Partner backend started", "address", config.ListenAddr, "database", "PostgreSQL + pgvector")
	select {
	case <-ctx.Done():
	case err = <-failed:
		if errors.Is(err, http.ErrServerClosed) {
			err = nil
		}
	}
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
