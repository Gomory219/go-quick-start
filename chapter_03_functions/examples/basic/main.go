package main

import "fmt"

func main() {
	fmt.Println("=== 普通函数示例 ===")

	demonstrateBasicFunction()
	demonstrateFunctionTypes()
	demonstrateVariadic()
}

// demonstrateBasicFunction 演示基本的函数定义和调用
// Go 的函数定义：func 函数名(参数) 返回值类型
func demonstrateBasicFunction() {
	fmt.Println("\n--- 基本函数 ---")

	// 调用函数
	sum := add(10, 20)
	fmt.Printf("add(10, 20) = %d\n", sum)

	// 调用无返回值函数
	greet("Go")

	// 调用多个参数
	result := calculate(10, 20, 5)
	fmt.Printf("calculate(10, 20, 5) = %d\n", result)
}

// add 演示基本函数定义
// 参数类型相同可以合并：func add(a, b int) int
func add(a int, b int) int {
	return a + b
}

// greet 无返回值函数
func greet(name string) {
	fmt.Printf("Hello, %s!\n", name)
}

// calculate 多个参数
func calculate(a, b, c int) int {
	return a + b - c
}

// demonstrateFunctionTypes 演示函数类型和函数作为值
// Go 的函数是一等公民，可以作为变量、参数、返回值
func demonstrateFunctionTypes() {
	fmt.Println("\n--- 函数类型 ---")

	// 定义函数类型
	type MathOp func(int, int) int

	// 函数作为变量
	var op MathOp = add
	result := op(5, 3)
	fmt.Printf("函数变量: op(5, 3) = %d\n", result)

	// 函数作为参数
	applyOperation(10, 5, multiply)
	applyOperation(10, 5, subtract)

	// 匿名函数
	anonymous := func(x int) int {
		return x * x
	}
	fmt.Printf("匿名函数: anonymous(5) = %d\n", anonymous(5))
}

// MathOp 函数类型别名
type MathOp func(int, int) int

// multiply 乘法函数
func multiply(a, b int) int {
	return a * b
}

// subtract 减法函数
func subtract(a, b int) int {
	return a - b
}

// applyOperation 函数作为参数
func applyOperation(a, b int, op MathOp) {
	result := op(a, b)
	fmt.Printf("applyOperation(%d, %d, op) = %d\n", a, b, result)
}

// demonstrateVariadic 演示可变参数函数
// Go 的可变参数使用 ... 语法，类似 Java 的 varargs
func demonstrateVariadic() {
	fmt.Println("\n--- 可变参数函数 ---")

	// 调用可变参数函数
	sum1 := sum(1, 2, 3)
	fmt.Printf("sum(1, 2, 3) = %d\n", sum1)

	sum2 := sum(10, 20, 30, 40)
	fmt.Printf("sum(10, 20, 30, 40) = %d\n", sum2)

	// 可以传入切片（需要展开）
	numbers := []int{1, 2, 3, 4, 5}
	sum3 := sum(numbers...)
	fmt.Printf("sum([]int{1,2,3,4,5}...) = %d\n", sum3)

	// 实际应用：格式化字符串
	formatMessage("用户", "Alice", 25)
}

// sum 可变参数函数
// ...int 表示可以接受任意数量的 int 参数
func sum(numbers ...int) int {
	total := 0
	for _, num := range numbers {
		total += num
	}
	return total
}

// formatMessage 可变参数的实际应用
func formatMessage(template string, args ...interface{}) {
	// 类似 fmt.Printf，但这里简化演示
	fmt.Printf("模板: %s, 参数数量: %d\n", template, len(args))
}
