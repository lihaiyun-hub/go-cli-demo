// main 包实现一个使用 urfave/cli 的简单计算器 CLI
// 提供 add/sub/mul/div 四个子命令，并包含统一的错误与退出码处理
package main

import (
	// 标准库：打印、日志、操作系统、字符串转浮点
	"fmt"
	"log"
	"os"
	"strconv"

	// 内部模块：基础四则运算实现
	"calculator-demo/calc"

	// 第三方库：CLI 框架 urfave/cli v2
	"github.com/urfave/cli/v2"
)

// parseArgs 解析两个位置参数 <x> <y>
// - 正常返回解析后的两个浮点数
// - 参数不足或解析失败时返回带退出码的错误（cli.Exit）
func parseArgs(c *cli.Context) (float64, float64, error) {
	// 参数数量校验：必须提供两个数字
	if c.NArg() < 2 {
		return 0, 0, cli.Exit("need two numbers", 2)
	}
	// 解析第一个参数
	x, err := strconv.ParseFloat(c.Args().Get(0), 64)
	if err != nil {
		return 0, 0, cli.Exit("invalid first number", 2)
	}
	// 解析第二个参数
	y, err := strconv.ParseFloat(c.Args().Get(1), 64)
	if err != nil {
		return 0, 0, cli.Exit("invalid second number", 2)
	}
	return x, y, nil
}

// main 构建并运行 CLI 应用
// - 定义应用名称与用法说明
// - 注册 add/sub/mul/div 四个子命令
// - 统一处理错误与退出码
func main() {
	app := &cli.App{
		Name:  "calculator",
		Usage: "A simple CLI calculator using urfave/cli",
		Commands: []*cli.Command{
			{
				Name:      "add",
				Usage:     "add <x> <y>",
				ArgsUsage: "<x> <y>",
				Action: func(c *cli.Context) error {
					// 解析参数并计算：加法
					x, y, err := parseArgs(c)
					if err != nil {
						return err
					}
					res, _ := calc.Add(x, y)
					fmt.Println(res)
					return nil
				},
			},
			{
				Name:      "sub",
				Usage:     "sub <x> <y>",
				ArgsUsage: "<x> <y>",
				Action: func(c *cli.Context) error {
					// 解析参数并计算：减法
					x, y, err := parseArgs(c)
					if err != nil {
						return err
					}
					res, _ := calc.Sub(x, y)
					fmt.Println(res)
					return nil
				},
			},
			{
				Name:      "mul",
				Usage:     "mul <x> <y>",
				ArgsUsage: "<x> <y>",
				Action: func(c *cli.Context) error {
					// 解析参数并计算：乘法
					x, y, err := parseArgs(c)
					if err != nil {
						return err
					}
					res, _ := calc.Mul(x, y)
					fmt.Println(res)
					return nil
				},
			},
			{
				Name:      "div",
				Usage:     "div <x> <y>",
				ArgsUsage: "<x> <y>",
				Action: func(c *cli.Context) error {
					// 解析参数并计算：除法；除以 0 返回带退出码的错误
					x, y, err := parseArgs(c)
					if err != nil {
						return err
					}
					res, err := calc.Div(x, y)
					if err != nil {
						return cli.Exit(err.Error(), 2)
					}
					fmt.Println(res)
					return nil
				},
			},
		},
	}
	// 运行应用并处理错误：
	// - 若为 cli.ExitCoder，按其定义的非零退出码退出并输出错误信息
	// - 其他错误视为不可恢复，直接致命退出
	if err := app.Run(os.Args); err != nil {
		if ec, ok := err.(cli.ExitCoder); ok {
			if ec.ExitCode() != 0 {
				fmt.Fprintln(os.Stderr, ec.Error())
				os.Exit(ec.ExitCode())
			}
		} else {
			log.Fatal(err)
		}
	}
}
