package main

import "fmt"

// 包级别变量声明
// 与 Java 的类成员变量类似，但 Go 的包级别变量属于包，而非类
var (
	// 全局配置（类似 Java 的静态常量）
	AppName    string = "Go Learning App"
	AppVersion string = "1.0.0"
)

// 常量声明
// Go 的常量使用 const 关键字，类似 Java 的 final
const (
	// 无类型常量（Go 的特色）
	Pi       = 3.14159
	MaxUsers = 100
	
	// 有类型常量
	StatusOK int = 200
)

// iota 是 Go 的常量生成器（类似枚举）
// 这是 Go 特有的特性，Java 需要使用 enum
const (
	StatusPending = iota  // 0
	StatusRunning         // 1
	StatusCompleted       // 2
	StatusFailed          // 3
)

func main() {
	fmt.Println("=== 变量与常量示例 ===")
	
	demonstrateVariables()
	demonstrateConstants()
	demonstrateIota()
}

// demonstrateVariables 演示变量的多种声明方式
func demonstrateVariables() {
	fmt.Println("\n--- 变量声明方式 ---")
	
	// 方式1：var + 类型（类似 Java 的显式类型声明）
	var name1 string = "Java Style"
	fmt.Printf("方式1: %s\n", name1)
	
	// 方式2：var + 类型推断（Go 推荐）
	var name2 = "Go Style"
	fmt.Printf("方式2: %s\n", name2)
	
	// 方式3：短变量声明（函数内使用，最常用）
	name3 := "Short Declaration"
	fmt.Printf("方式3: %s\n", name3)
	
	// 方式4：批量声明
	var (
		age    int    = 25
		height float64 = 175.5
		active bool   = true
	)
	fmt.Printf("批量声明: age=%d, height=%.1f, active=%v\n", age, height, active)
	
	// 方式5：多变量声明（一行）
	var x, y int = 1, 2
	fmt.Printf("多变量: x=%d, y=%d\n", x, y)
	
	// 方式6：交换变量（Go 的语法糖）
	x, y = y, x
	fmt.Printf("交换后: x=%d, y=%d\n", x, y)
}

// demonstrateConstants 演示常量的使用
func demonstrateConstants() {
	fmt.Println("\n--- 常量演示 ---")
	
	// 使用包级别常量
	fmt.Printf("应用名称: %s\n", AppName)
	fmt.Printf("Pi 值: %.5f\n", Pi)
	fmt.Printf("最大用户数: %d\n", MaxUsers)
	
	// 局部常量
	const localConst = "局部常量"
	fmt.Printf("局部常量: %s\n", localConst)
	
	// 常量不能修改（编译错误）
	// Pi = 3.14  // ❌ 编译错误：cannot assign to Pi
}

// demonstrateIota 演示 iota 的使用（Go 的枚举替代方案）
func demonstrateIota() {
	fmt.Println("\n--- iota 枚举演示 ---")
	
	// iota 在 const 块中自动递增
	fmt.Printf("状态值: Pending=%d, Running=%d, Completed=%d, Failed=%d\n",
		StatusPending, StatusRunning, StatusCompleted, StatusFailed)
	
	// 更复杂的 iota 用法
	const (
		KB = 1 << (10 * iota)  // 1 << 0 = 1
		MB                      // 1 << 10 = 1024
		GB                      // 1 << 20 = 1048576
		TB                      // 1 << 30 = 1073741824
	)
	fmt.Printf("单位: KB=%d, MB=%d, GB=%d, TB=%d\n", KB, MB, GB, TB)
}
