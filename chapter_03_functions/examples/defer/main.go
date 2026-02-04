package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Println("=== defer 延迟执行示例 ===")

	demonstrateBasicDefer()
	demonstrateDeferOrder()
	demonstrateResourceCleanup()
	demonstrateDeferWithPanic()
}

// demonstrateBasicDefer 演示 defer 的基本用法
// defer 用于延迟执行，常用于资源清理
func demonstrateBasicDefer() {
	fmt.Println("\n--- defer 基本用法 ---")

	// defer 语句会在函数返回前执行
	defer fmt.Println("defer: 清理工作1")
	defer fmt.Println("defer: 清理工作2")

	fmt.Println("正常执行")
	// 函数返回前，会执行 defer 语句
	// 输出顺序：正常执行 -> defer: 清理工作2 -> defer: 清理工作1
}

// demonstrateDeferOrder 演示 defer 的执行顺序
// defer 的执行顺序是 LIFO（后进先出）
func demonstrateDeferOrder() {
	fmt.Println("\n--- defer 执行顺序 ---")

	fmt.Println("开始")
	defer fmt.Println("defer 1")
	defer fmt.Println("defer 2")
	defer fmt.Println("defer 3")
	fmt.Println("结束")

	// 输出顺序：
	// 开始
	// 结束
	// defer 3
	// defer 2
	// defer 1
	// （LIFO：后进先出）
}

// demonstrateResourceCleanup 演示 defer 用于资源清理
// 这是 defer 最常见的用途：确保资源被释放
func demonstrateResourceCleanup() {
	fmt.Println("\n--- defer 资源清理 ---")

	// 模拟文件操作
	err := readFile("example.txt")
	if err != nil {
		fmt.Printf("读取文件失败: %v\n", err)
	}

	// 对比 Java：
	// Java 使用 try-finally：
	// FileInputStream file = null;
	// try {
	//     file = new FileInputStream("example.txt");
	//     // 使用 file...
	// } finally {
	//     if (file != null) {
	//         file.close();
	//     }
	// }
	//
	// Go 的 defer 更简洁：
	// file, err := os.Open("example.txt")
	// if err != nil {
	//     return err
	// }
	// defer file.Close()  // 资源获取后立即 defer 释放
	// // 使用 file...
}

// readFile 演示文件读取（模拟）
func readFile(filename string) error {
	// 模拟打开文件
	fmt.Printf("打开文件: %s\n", filename)

	// defer 确保文件关闭（即使发生错误）
	defer func() {
		fmt.Printf("关闭文件: %s\n", filename)
	}()

	// 模拟读取操作
	fmt.Println("读取文件内容...")

	// 如果发生错误，defer 仍然会执行
	if filename == "error.txt" {
		return fmt.Errorf("文件读取错误")
	}

	return nil
}

// demonstrateDeferWithPanic 演示 defer 与 panic
// defer 即使在 panic 时也会执行，这很重要
func demonstrateDeferWithPanic() {
	fmt.Println("\n--- defer 与 panic ---")

	// 测试1：正常返回
	fmt.Println("测试1：正常返回")
	safeOperation(false)
	fmt.Println("测试1完成")

	// 测试2：发生 panic
	fmt.Println("\n测试2：发生 panic")
	safeOperation(true)
	fmt.Println("测试2完成（这行不会执行）")
}

// safeOperation 安全的操作（演示 defer 在 panic 时也执行）
func safeOperation(shouldPanic bool) {
	// defer 确保清理工作执行（即使 panic）
	defer func() {
		fmt.Println("defer: 清理资源（即使 panic 也会执行）")
	}()

	fmt.Println("执行操作...")

	if shouldPanic {
		panic("发生 panic！")
	}

	fmt.Println("操作完成")
}

// 实际应用示例：锁的释放
type Counter struct {
	value int
}

func (c *Counter) Increment() {
	// 模拟加锁
	fmt.Println("加锁")
	defer func() {
		fmt.Println("释放锁")
	}()

	c.value++
	fmt.Printf("值增加为: %d\n", c.value)
}

// 实际应用示例：数据库连接关闭
func queryDatabase() error {
	// 模拟连接数据库
	fmt.Println("连接数据库")
	defer func() {
		fmt.Println("关闭数据库连接")
	}()

	// 执行查询
	fmt.Println("执行查询...")
	return nil
}

// 实际应用示例：HTTP 响应关闭
func handleRequest() {
	// 模拟创建响应
	fmt.Println("创建 HTTP 响应")
	defer func() {
		fmt.Println("关闭 HTTP 响应")
	}()

	// 处理请求
	fmt.Println("处理请求...")
}

// ⚠️ 注意事项示例

func demonstrateDeferValueCapture() {
	fmt.Println("\n--- defer 参数求值时机 ---")

	// ⚠️ 注意：defer 的参数在声明时求值
	i := 0
	defer fmt.Println("defer 1: i =", i)  // i 的值是 0

	i = 1
	defer fmt.Println("defer 2: i =", i)  // i 的值是 1

	// 输出：
	// defer 2: i = 1
	// defer 1: i = 0

	// ✅ 正确：使用闭包捕获最新值
	j := 0
	defer func() {
		fmt.Println("defer 闭包: j =", j)  // 闭包捕获，值是 1
	}()
	j = 1

	// 输出：defer 闭包: j = 1
}
