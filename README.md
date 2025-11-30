# calculator-demo

一个使用 Go 1.21 和 urfave/cli v2 实现的简单命令行计算器。提供 `add`/`sub`/`mul`/`div` 四个子命令，具备统一的错误提示与退出码。

## 环境要求
- Go 1.21+

## 快速开始
在项目根目录：

```bash
go run ./cmd add 1 2
go run ./cmd sub 5 3
go run ./cmd mul 2 4
go run ./cmd div 8 2

# 构建二进制
go build -o calculator ./cmd
./calculator add 1 2
```

## 命令说明
- `add <x> <y>`：加法
- `sub <x> <y>`：减法
- `mul <x> <y>`：乘法
- `div <x> <y>`：除法（当 `y == 0` 时返回错误）

查看帮助：

```bash
./calculator --help
./calculator add --help
```

## 错误与退出码
- 正常：退出码 `0`
- 参数不足或无法解析：退出码 `2`（错误信息会输出到 stderr）
- 除以 0：退出码 `2`（错误信息 `division by zero`）
- 其他不可恢复错误：退出码 `1`（极少出现）

示例：

```bash
# 参数不足
go run ./cmd add 1
# 输出：need two numbers（stderr），退出码 2

# 除以 0
go run ./cmd div 1 0
# 输出：division by zero（stderr），退出码 2
```

## 项目结构
```
calculator-demo/
├── calc/
│   └── calc.go
├── cmd/
│   └── main.go
├── go.mod
└── go.sum
```



