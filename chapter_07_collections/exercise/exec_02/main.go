package main

import "fmt"

// 练习2：Map 操作

// 题目描述：
// 编写函数实现 Map 的常用操作。
// 要求：
// 1. countWords(text string) map[string]int：统计单词出现次数
// 2. mergeMaps(m1, m2 map[string]int) map[string]int：合并两个 map
// 3. getKeys(m map[string]int) []string：获取所有键

// TODO: 实现 countWords 函数
func countWords(text string) map[string]int {
	// 在这里实现
	// 提示：使用 strings.Fields 分割字符串
	return nil
}

// TODO: 实现 mergeMaps 函数
func mergeMaps(m1, m2 map[string]int) map[string]int {
	// 在这里实现
	// 提示：遍历 m2，合并到 m1
	return nil
}

// TODO: 实现 getKeys 函数
func getKeys(m map[string]int) []string {
	// 在这里实现
	// 提示：使用 range 遍历，收集键
	return nil
}

func main() {
	fmt.Println("=== 练习2：Map 操作 ===")

	text := "hello world hello go world"
	counts := countWords(text)
	fmt.Printf("单词统计: %v\n", counts)

	m1 := map[string]int{"a": 1, "b": 2}
	m2 := map[string]int{"b": 3, "c": 4}
	merged := mergeMaps(m1, m2)
	fmt.Printf("合并: %v\n", merged)

	keys := getKeys(counts)
	fmt.Printf("键列表: %v\n", keys)
}
