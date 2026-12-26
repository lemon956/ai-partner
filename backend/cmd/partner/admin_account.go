package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"

	"golang.org/x/term"
	"partner/backend/internal/companion"
)

// Optional offline helper. It never opens a database, updates the configuration,
// or accepts a password on the command line.
// hashAdminPassword 只负责离线生成管理员密码摘要。输出用于部署配置，原始密码不应进入日志。
func hashAdminPassword() error {
	if len(os.Args) != 2 {
		return errors.New("请通过标准输入提供密码，不要把密码放在命令参数中")
	}
	var password []byte
	if fd := int(os.Stdin.Fd()); term.IsTerminal(fd) {
		fmt.Fprint(os.Stderr, "输入要生成哈希的密码（不会显示）：")
		var err error
		password, err = term.ReadPassword(fd)
		fmt.Fprintln(os.Stderr)
		if err != nil {
			return err
		}
	} else {
		reader := bufio.NewScanner(os.Stdin)
		if !reader.Scan() {
			return errors.New("请通过标准输入提供一行密码")
		}
		password = reader.Bytes()
	}
	defer clear(password)
	hash, err := companion.HashAdminPassword(password)
	if err != nil {
		return err
	}
	fmt.Printf("PARTNER_ADMIN_PASSWORD_HASH='%s'\n", hash)
	return nil
}
