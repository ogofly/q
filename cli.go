package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"

	"golang.org/x/term"

	"q/internal/auth"
	"q/internal/store"
)

func userCmd(args []string) error {
	if len(args) == 0 {
		return errors.New("用法：q user add|list|passwd|disable|enable ...")
	}
	switch args[0] {
	case "add":
		return userAdd(args[1:])
	case "list":
		return userList(args[1:])
	case "passwd":
		return userPasswd(args[1:])
	case "disable":
		return userSetDisabled(args[1:], true)
	case "enable":
		return userSetDisabled(args[1:], false)
	default:
		return fmt.Errorf("未知 user 子命令 %q", args[0])
	}
}

func userAdd(args []string) error {
	fs := flag.NewFlagSet("user add", flag.ContinueOnError)
	data := fs.String("data", "./data", "数据目录")
	name := fs.String("name", "", "显示名")
	role := fs.String("role", "", "岗位（仅展示）")
	password := fs.String("password", "", "密码（省略则交互输入）")
	pos, err := parsePositional(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 1 {
		return errors.New("用法：q user add <用户名> [--name 姓名] [--role 岗位] [--password 密码]")
	}
	pw, err := newPassword(*password)
	if err != nil {
		return err
	}
	hash, err := auth.HashPassword(pw)
	if err != nil {
		return err
	}
	st, err := store.Open(*data)
	if err != nil {
		return err
	}
	defer st.Close()
	u, err := st.CreateUser(context.Background(), pos[0], *name, *role, hash)
	if err != nil {
		return err
	}
	fmt.Printf("已创建 %s（%s）\n", u.Username, u.Name)
	return nil
}

func userList(args []string) error {
	fs := flag.NewFlagSet("user list", flag.ContinueOnError)
	data := fs.String("data", "./data", "数据目录")
	if err := fs.Parse(args); err != nil {
		return err
	}
	st, err := store.Open(*data)
	if err != nil {
		return err
	}
	defer st.Close()
	users, err := st.ListUsers(context.Background())
	if err != nil {
		return err
	}
	for _, u := range users {
		state := ""
		if u.Disabled {
			state = "（已停用）"
		}
		fmt.Printf("%s\t%s\t%s%s\n", u.Username, u.Name, u.Role, state)
	}
	return nil
}

func userPasswd(args []string) error {
	fs := flag.NewFlagSet("user passwd", flag.ContinueOnError)
	data := fs.String("data", "./data", "数据目录")
	password := fs.String("password", "", "密码（省略则交互输入）")
	pos, err := parsePositional(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 1 {
		return errors.New("用法：q user passwd <用户名> [--password 密码]")
	}
	pw, err := newPassword(*password)
	if err != nil {
		return err
	}
	hash, err := auth.HashPassword(pw)
	if err != nil {
		return err
	}
	st, err := store.Open(*data)
	if err != nil {
		return err
	}
	defer st.Close()
	if err := st.SetPassword(context.Background(), pos[0], hash); err != nil {
		return err
	}
	fmt.Println("密码已更新")
	return nil
}

func userSetDisabled(args []string, disabled bool) error {
	fs := flag.NewFlagSet("user disable", flag.ContinueOnError)
	data := fs.String("data", "./data", "数据目录")
	pos, err := parsePositional(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 1 {
		return errors.New("用法：q user disable|enable <用户名>")
	}
	st, err := store.Open(*data)
	if err != nil {
		return err
	}
	defer st.Close()
	if err := st.SetUserDisabled(context.Background(), pos[0], disabled); err != nil {
		return err
	}
	fmt.Println("已更新")
	return nil
}

// parsePositional lets flags appear before or after the positional argument.
// All CLI flags take a value, so each one consumes the next argument.
func parsePositional(fs *flag.FlagSet, args []string) ([]string, error) {
	var pos, flagArgs []string
	for i := 0; i < len(args); i++ {
		if strings.HasPrefix(args[i], "-") && args[i] != "-" {
			flagArgs = append(flagArgs, args[i])
			if !strings.Contains(args[i], "=") && i+1 < len(args) {
				flagArgs = append(flagArgs, args[i+1])
				i++
			}
			continue
		}
		pos = append(pos, args[i])
	}
	return pos, fs.Parse(flagArgs)
}

func newPassword(flagValue string) (string, error) {
	pw := flagValue
	if pw == "" {
		first, err := readPassword("密码: ")
		if err != nil {
			return "", err
		}
		second, err := readPassword("再次输入: ")
		if err != nil {
			return "", err
		}
		if first != second {
			return "", errors.New("两次输入不一致")
		}
		pw = first
	}
	if len([]rune(pw)) < 8 {
		return "", errors.New("密码至少 8 个字符")
	}
	return pw, nil
}

// readPassword hides input on a terminal and falls back to a plain line when piped.
func readPassword(prompt string) (string, error) {
	fmt.Fprint(os.Stderr, prompt)
	if term.IsTerminal(int(os.Stdin.Fd())) {
		b, err := term.ReadPassword(int(os.Stdin.Fd()))
		fmt.Fprintln(os.Stderr)
		return string(b), err
	}
	line, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil && line == "" {
		return "", err
	}
	return strings.TrimRight(line, "\r\n"), nil
}
