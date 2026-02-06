package main

import (
	"exercise/exec_03/public/client"
	"fmt"
	// TODO: 导入 database 包（在 internal 中）
	// TODO: 导入 client 包（在 public 中）
)

func main() {
	fmt.Print("=== Internal 目录使用演示 ===\n\n")

	// TODO: 1. 创建数据库连接
	// TODO: 2. 创建客户端
	// TODO: 3. 查询用户
	// TODO: 4. 关闭连接

	// fmt.Println("请完成练习：")
	// fmt.Println("1. 在 internal/database/ 中创建 db.go")
	// fmt.Println("2. 在 public/client/ 中创建 client.go")
	// fmt.Println("3. 在 main.go 中使用这些包")
	client := client.NewClient()
	fmt.Println(client.Query())
}
