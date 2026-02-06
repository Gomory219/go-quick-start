package main

import (
	"errors"
	"fmt"
)

func main() {
	fmt.Println("=== Go 错误 vs Java 异常 ===")

	demonstratePhilosophy()
	demonstrateErrorHandling()
	demonstratePerformance()
}

// demonstratePhilosophy 演示设计哲学差异
func demonstratePhilosophy() {
	fmt.Println("\n--- 设计哲学 ---")

	// Go：错误是值，通过返回值传递
	result, err := divide(10, 2)
	if err != nil {
		fmt.Printf("Go 错误处理: %v\n", err)
	} else {
		fmt.Printf("Go 结果: %.2f\n", result)
	}

	// 对比 Java：
	// Java：错误是异常，通过 throw/catch 传递
	// try {
	//     double result = divide(10, 2);
	// } catch (ArithmeticException e) {
	//     System.out.println("错误: " + e.getMessage());
	// }

	fmt.Println("\n关键差异：")
	fmt.Println("1. Go：错误是值，必须显式处理")
	fmt.Println("2. Java：异常是控制流，可以忽略")
	fmt.Println("3. Go：错误处理代码清晰可见")
	fmt.Println("4. Java：异常处理可能隐藏在调用栈中")
}

// divide 除法运算
func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("除数不能为0")
	}
	return a / b, nil
}

// demonstrateErrorHandling 演示错误处理模式
func demonstrateErrorHandling() {
	fmt.Println("\n--- 错误处理模式 ---")

	// Go 的标准模式：快速返回
	result, err := processData("test")
	if err != nil {
		fmt.Printf("处理失败: %v\n", err)
		return
	}
	fmt.Printf("处理成功: %s\n", result)

	// 对比 Java：
	// Java 使用 try-catch:
	// try {
	//     String result = processData("test");
	//     System.out.println("处理成功: " + result);
	// } catch (Exception e) {
	//     System.out.println("处理失败: " + e.getMessage());
	// }
}

// processData 处理数据
func processData(input string) (string, error) {
	if input == "" {
		return "", errors.New("输入不能为空")
	}
	return "处理后的数据", nil
}

// demonstratePerformance 演示性能差异
func demonstratePerformance() {
	fmt.Println("\n--- 性能差异 ---")

	fmt.Println("Go 错误处理：")
	fmt.Println("- 返回值：O(1)，无额外开销")
	fmt.Println("- 错误检查：简单的 if 语句")
	fmt.Println("- 适合：频繁的错误检查")

	fmt.Println("\nJava 异常处理：")
	fmt.Println("- 异常抛出：需要栈展开，有开销")
	fmt.Println("- 异常捕获：需要查找调用栈")
	fmt.Println("- 适合：异常情况，不应该频繁发生")

	fmt.Println("\n结论：")
	fmt.Println("- Go 的错误适合频繁检查（如 IO 操作）")
	fmt.Println("- Java 的异常适合异常情况（如系统错误）")
}
