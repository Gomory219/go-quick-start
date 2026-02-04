package utils

import "fmt"

// ShowUtils 演示如何在不同包中组织代码
// 注意：函数名首字母大写表示"导出"（public），小写表示"未导出"（package-private）
// 这与 Java 的 public/private 类似，但 Go 通过首字母大小写实现
func ShowUtils() {
	fmt.Println("\n--- 工具包演示 ---")
	fmt.Println("这是来自 utils 包的函数")
	
	// 调用未导出的函数（只能在包内调用）
	showInternal()
}

// showInternal 是未导出的函数（首字母小写）
// 类似 Java 的 private 方法，只能在包内使用
func showInternal() {
	fmt.Println("这是包内部的函数（外部无法访问）")
}
