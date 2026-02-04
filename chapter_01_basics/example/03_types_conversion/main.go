package main

import (
	"fmt"
	"strconv"
)

func main() {
	fmt.Println("=== 类型转换示例 ===")

	demonstrateTypeConversion()
	demonstrateStringConversion()
	demonstrateTypeAssertion()
}

// demonstrateTypeConversion 演示基本类型转换
// Go 要求显式类型转换，不能隐式转换（与 Java 不同）
func demonstrateTypeConversion() {
	fmt.Println("\n--- 基本类型转换 ---")

	var i int = 42
	var f float64 = float64(i) // 必须显式转换
	var u uint = uint(i)

	fmt.Printf("int: %d -> float64: %.2f -> uint: %d\n", i, f, u)

	// ❌ 错误示例（编译错误）
	// var f2 float64 = i  // cannot use i (type int) as type float64

	// ✅ 正确：显式转换
	var f2 float64 = float64(i)
	fmt.Printf("显式转换: %d -> %.2f\n", i, f2)

	// 浮点数转整数（截断，不是四舍五入）
	var pi float64 = 3.14159
	var intPi int = int(pi)
	fmt.Printf("浮点数 %.5f 转整数: %d (注意：是截断，不是四舍五入)\n", pi, intPi)
}

// demonstrateStringConversion 演示字符串与数值的转换
// Go 使用 strconv 包进行字符串转换，类似 Java 的 Integer.parseInt()
func demonstrateStringConversion() {
	fmt.Println("\n--- 字符串转换 ---")

	// 字符串转整数
	str := "123"
	num, err := strconv.Atoi(str) // ASCII to Integer
	if err != nil {
		fmt.Printf("转换失败: %v\n", err)
	} else {
		fmt.Printf("字符串 '%s' -> 整数: %d\n", str, num)
	}

	// 整数转字符串
	num2 := 456
	str2 := strconv.Itoa(num2) // Integer to ASCII
	fmt.Printf("整数 %d -> 字符串: '%s'\n", num2, str2)

	// 字符串转浮点数
	str3 := "3.14"
	f, err := strconv.ParseFloat(str3, 64)
	if err != nil {
		fmt.Printf("转换失败: %v\n", err)
	} else {
		fmt.Printf("字符串 '%s' -> 浮点数: %.2f\n", str3, f)
	}

	// 浮点数转字符串
	f2 := 2.718
	str4 := strconv.FormatFloat(f2, 'f', 2, 64)
	fmt.Printf("浮点数 %.3f -> 字符串: '%s'\n", f2, str4)

	// 与 Java 对比：
	// Java: Integer.parseInt("123") 或 String.valueOf(123)
	// Go:   strconv.Atoi("123") 或 strconv.Itoa(123)
}

// demonstrateTypeAssertion 演示类型断言（类似 Java 的 instanceof + 强制转换）
func demonstrateTypeAssertion() {
	fmt.Println("\n--- 类型断言（后续章节详细讲解）---")

	// 这里先简单演示，详细内容在接口章节
	var i interface{} = "Hello"

	// 类型断言：检查接口值的实际类型
	if s, ok := i.(string); ok {
		fmt.Printf("类型断言成功: %s\n", s)
	}

	// 类似 Java 的：
	// if (obj instanceof String) {
	//     String s = (String) obj;
	// }
}
