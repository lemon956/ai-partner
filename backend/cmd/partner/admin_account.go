package main

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"golang.org/x/term"
	"partner/backend/internal/companion"
)

func setAdminAccount() error {
	if len(os.Args) != 3 {
		return errors.New("用法：partner set-admin <账号>，密码通过终端或标准输入读取")
	}
	fd := int(os.Stdin.Fd())
	var password []byte
	if term.IsTerminal(fd) {
		fmt.Fprint(os.Stderr, "设置管理员密码（15 至 128 个字符，输入时不显示）：")
		first, err := term.ReadPassword(fd)
		fmt.Fprintln(os.Stderr)
		if err != nil {
			return err
		}
		defer clear(first)
		fmt.Fprint(os.Stderr, "确认密码：")
		second, err := term.ReadPassword(fd)
		fmt.Fprintln(os.Stderr)
		if err != nil {
			return err
		}
		defer clear(second)
		if !bytes.Equal(first, second) {
			return errors.New("两次密码不一致，未修改账号")
		}
		password = first
	} else {
		scanner := bufio.NewScanner(os.Stdin)
		if !scanner.Scan() {
			return errors.New("请通过标准输入提供一行密码")
		}
		password = scanner.Bytes()
		defer clear(password)
	}
	config, err := companion.LoadDeploymentConfig(companion.ConfigPathFromEnv())
	if err != nil {
		return err
	}
	if config.AccessToken != "" && string(password) == config.AccessToken {
		return errors.New("不能复用客户端访问令牌作为管理员密码")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	store, err := companion.OpenStoreWithPassword(ctx, config.DatabaseURL, config.DatabasePassword)
	if err != nil {
		return errors.New("连接部署数据库失败，请检查服务配置")
	}
	defer store.Close()
	if err := store.SetAdminAccount(ctx, os.Args[2], password); err != nil {
		return err
	}
	fmt.Println("管理员账号已设置。原管理会话已失效，请在 /admin/ 使用新账号和密码登录。")
	return nil
}
