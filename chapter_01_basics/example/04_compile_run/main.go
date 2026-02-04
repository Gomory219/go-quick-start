package main

import (
	"fmt"
	"runtime"
)

func main() {
	fmt.Println("=== Go 编译与运行示例 ===")

	// 显示当前运行环境信息
	fmt.Printf("操作系统: %s\n", runtime.GOOS)
	fmt.Printf("架构: %s\n", runtime.GOARCH)
	fmt.Printf("Go 版本: %s\n", runtime.Version())

	fmt.Println("\n提示：")
	fmt.Println("1. 使用 'go run main.go' 直接运行")
	fmt.Println("2. 使用 'go build main.go' 编译")
	fmt.Println("3. 使用 'go build -o app main.go' 指定输出文件名")
	fmt.Println("4. 编译后的可执行文件是单一文件，无需 Go 环境即可运行")
}
