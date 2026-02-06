package main

import (
	"exercise/exec_02/config"
	"fmt"
	// TODO: 导入 config 包
)

func main() {
	fmt.Print("=== 配置管理演示 ===\n\n")

	// TODO: 使用 config 包读取配置
	// 1. 加载配置
	// 2. 获取字符串配置
	// 3. 获取整数配置
	// 4. 获取布尔配置
	// 5. 设置环境变量并测试
	cfg := config.Cfg
	fmt.Println(cfg.Connection)
	fmt.Println(cfg.Password)
	fmt.Println(cfg.Port)
	fmt.Println(cfg.UseSSL)
	fmt.Println(cfg.Username)
}
