package main

import "fmt"

func main() {
	fmt.Println("=== for 循环示例 ===")

	demonstrateTraditionalFor()
	demonstrateWhileStyle()
	demonstrateInfiniteLoop()
	demonstrateRangeSlice()
	demonstrateRangeMap()
	demonstrateRangeString()
	demonstrateBreakContinue()
}

// demonstrateTraditionalFor 演示传统三段式 for（类似 Java 的 for）
// Go 的 for 三段式：初始化；条件；后置操作
func demonstrateTraditionalFor() {
	fmt.Println("\n--- 传统三段式 for ---")

	// 方式1：完整三段式
	for i := 0; i < 5; i++ {
		fmt.Printf("i = %d\n", i)
	}

	// 方式2：只写条件（类似 while）
	// 注意：初始化必须在外部
	j := 0
	for j < 5 {
		fmt.Printf("j = %d\n", j)
		j++
	}

	// 对比 Java：
	// for (int i = 0; i < 5; i++) {
	//     System.out.println("i = " + i);
	// }
}

// demonstrateWhileStyle 演示类似 while 的用法
// Go 没有 while 关键字，用 for condition 实现
func demonstrateWhileStyle() {
	fmt.Println("\n--- while 风格循环 ---")

	count := 0
	for count < 3 {
		fmt.Printf("计数: %d\n", count)
		count++
	}

	// 对比 Java：
	// int count = 0;
	// while (count < 3) {
	//     System.out.println("计数: " + count);
	//     count++;
	// }
}

// demonstrateInfiniteLoop 演示无限循环
// Go 用 for {} 实现无限循环，类似 Java 的 while(true)
func demonstrateInfiniteLoop() {
	fmt.Println("\n--- 无限循环（模拟）---")

	// 实际应用中，无限循环通常配合 break 使用
	attempts := 0
	for {
		attempts++
		if attempts >= 3 {
			fmt.Printf("尝试 %d 次后退出\n", attempts)
			break
		}
		fmt.Printf("尝试第 %d 次\n", attempts)
	}

	// 对比 Java：
	// int attempts = 0;
	// while (true) {
	//     attempts++;
	//     if (attempts >= 3) {
	//         break;
	//     }
	// }
}

// demonstrateRangeSlice 演示 range 遍历切片
// range 是 Go 遍历集合的标准方式，类似 Java 的 for-each
func demonstrateRangeSlice() {
	fmt.Println("\n--- range 遍历切片 ---")

	numbers := []int{10, 20, 30, 40, 50}

	// 方式1：获取索引和值
	fmt.Println("方式1：索引 + 值")
	for index, value := range numbers {
		fmt.Printf("  [%d] = %d\n", index, value)
	}

	// 方式2：只要值（用 _ 忽略索引）
	fmt.Println("方式2：只要值")
	for _, value := range numbers {
		fmt.Printf("  值: %d\n", value)
	}

	// 方式3：只要索引
	fmt.Println("方式3：只要索引")
	for index := range numbers {
		fmt.Printf("  索引: %d\n", index)
	}

	// 对比 Java：
	// for (int i = 0; i < numbers.length; i++) {
	//     System.out.println(i + ": " + numbers[i]);
	// }
	// 或
	// for (int num : numbers) {
	//     System.out.println(num);
	// }
}

// demonstrateRangeMap 演示 range 遍历 map
// map 的遍历顺序是随机的（Go 的设计：避免依赖顺序）
func demonstrateRangeMap() {
	fmt.Println("\n--- range 遍历 map ---")

	userMap := map[string]int{
		"Alice":   25,
		"Bob":     30,
		"Charlie": 35,
	}

	// 遍历 map：key + value
	for name, age := range userMap {
		fmt.Printf("  %s: %d 岁\n", name, age)
	}

	// 只要 key
	fmt.Println("只要 key：")
	for name := range userMap {
		fmt.Printf("  %s\n", name)
	}

	// ⚠️ 重要：map 的遍历顺序是随机的
	// 这是 Go 的设计哲学：避免程序员依赖 map 的顺序
	// 如果需要有序，应该使用切片 + 排序
}

// demonstrateRangeString 演示 range 遍历字符串
// 字符串遍历时，range 返回的是 Unicode 码点（rune），不是字节
func demonstrateRangeString() {
	fmt.Println("\n--- range 遍历字符串 ---")

	str := "Hello, 世界"

	// range 字符串：返回索引和 rune（Unicode 码点）
	fmt.Println("方式1：索引 + rune")
	for i, r := range str {
		fmt.Printf("  [%d] = %c (Unicode: %d)\n", i, r, r)
	}

	// 注意：中文字符可能占用多个字节
	// range 返回的是逻辑位置（rune），不是字节位置
	fmt.Println("方式2：只要 rune")
	for _, r := range str {
		fmt.Printf("  %c", r)
	}
	fmt.Println()
}

// demonstrateBreakContinue 演示 break 和 continue
// break：跳出循环
// continue：跳过本次迭代，继续下次
func demonstrateBreakContinue() {
	fmt.Println("\n--- break 和 continue ---")

	// break 示例：找到目标后退出
	fmt.Println("break 示例：找到 8 后退出")
	for i := 0; i < 10; i++ {
		if i == 8 {
			fmt.Printf("找到 %d，退出\n", i)
			break
		}
		if i < 5 {
			continue // 跳过前 5 次
		}
		fmt.Printf("  i = %d\n", i)
	}

	// continue 示例：跳过偶数
	fmt.Println("continue 示例：只打印奇数")
	for i := 1; i <= 10; i++ {
		if i%2 == 0 {
			continue // 跳过偶数
		}
		fmt.Printf("  %d", i)
	}
	fmt.Println()
}
