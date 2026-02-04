package main

import (
	"fmt"
	"quick-start-cursor/chapter_01_basics/example/01_project_structure/utils"
)

// main 函数是程序的入口点
// 与 Java 的 public static void main(String[] args) 类似
// 但 Go 的 main 函数不接受参数（命令行参数通过 os.Args 获取）
func main() {
	fmt.Println("=== Go 项目结构示例 ===")

	// 调用同包内的函数
	showBasicTypes()

	// 调用其他包的函数（需要 import）
	utils.ShowUtils()
}

// showBasicTypes 演示 Go 的基本类型
func showBasicTypes() {
	fmt.Println("\n--- 基本类型演示 ---")

	// 1. 布尔类型
	var isGo bool = true
	fmt.Printf("布尔值: %v, 类型: %T\n", isGo, isGo)

	// 2. 字符串类型（不可变，类似 Java）
	var name string = "Go Language"
	fmt.Printf("字符串: %s, 长度: %d\n", name, len(name))

	// 3. 整数类型
	var age int = 25
	var count int64 = 1000
	fmt.Printf("int: %d, int64: %d\n", age, count)

	// 4. 浮点数类型
	var price float64 = 99.99
	fmt.Printf("浮点数: %.2f\n", price)

	// 5. 类型推断（推荐写法）
	language := "Go" // 编译器自动推断为 string
	version := 1.21  // 编译器自动推断为 float64（注意：不是 int！）
	fmt.Printf("语言: %s, 版本: %.2f\n", language, version)

	// 6. 零值演示（Go 的变量都有零值）
	var zeroInt int
	var zeroStr string
	var zeroBool bool
	fmt.Printf("int 零值: %d, string 零值: '%s', bool 零值: %v\n",
		zeroInt, zeroStr, zeroBool)
}
