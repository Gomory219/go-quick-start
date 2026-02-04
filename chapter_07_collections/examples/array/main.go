package main

import "fmt"

func main() {
	fmt.Println("=== 数组示例 ===")

	demonstrateArrayBasic()
	demonstrateArrayValueType()
	demonstrateArrayIteration()
}

// demonstrateArrayBasic 演示数组基本用法
// Go 的数组是值类型，长度固定
func demonstrateArrayBasic() {
	fmt.Println("\n--- 数组基本用法 ---")

	// 方式1：声明后初始化
	var arr1 [5]int
	fmt.Printf("零值数组: %v\n", arr1)

	// 方式2：字面量初始化
	arr2 := [5]int{1, 2, 3, 4, 5}
	fmt.Printf("初始化数组: %v\n", arr2)

	// 方式3：长度推断
	arr3 := [...]int{1, 2, 3}
	fmt.Printf("长度推断: %v, 长度: %d\n", arr3, len(arr3))

	// 方式4：指定索引初始化
	arr4 := [5]int{1: 10, 3: 30}
	fmt.Printf("指定索引: %v\n", arr4)

	// 对比 Java：
	// int[] arr = new int[5];
	// int[] arr = {1, 2, 3, 4, 5};
}

// demonstrateArrayValueType 演示数组是值类型
// Go 的数组赋值会复制整个数组
func demonstrateArrayValueType() {
	fmt.Println("\n--- 数组是值类型 ---")

	arr1 := [3]int{1, 2, 3}
	arr2 := arr1  // 复制整个数组
	arr2[0] = 99

	fmt.Printf("arr1: %v\n", arr1)  // [1 2 3]
	fmt.Printf("arr2: %v\n", arr2)  // [99 2 3]

	// 对比 Java：
	// Java 的数组是引用类型，赋值是引用复制
	// int[] arr1 = {1, 2, 3};
	// int[] arr2 = arr1;  // 引用复制
	// arr2[0] = 99;  // arr1 也会改变
}

// demonstrateArrayIteration 演示数组遍历
func demonstrateArrayIteration() {
	fmt.Println("\n--- 数组遍历 ---")

	arr := [5]int{10, 20, 30, 40, 50}

	// 方式1：索引遍历
	fmt.Println("索引遍历:")
	for i := 0; i < len(arr); i++ {
		fmt.Printf("  [%d] = %d\n", i, arr[i])
	}

	// 方式2：range 遍历
	fmt.Println("range 遍历:")
	for i, v := range arr {
		fmt.Printf("  [%d] = %d\n", i, v)
	}

	// 方式3：只要值
	fmt.Println("只要值:")
	for _, v := range arr {
		fmt.Printf("  %d ", v)
	}
	fmt.Println()
}
