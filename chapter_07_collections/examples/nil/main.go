package main

import "fmt"

func main() {
	fmt.Println("=== nil vs empty ===")

	demonstrateNilVsEmpty()
	demonstrateNilSlice()
	demonstrateEmptySlice()
}

// demonstrateNilVsEmpty 演示 nil vs empty
// 这是 Go 的重要概念
func demonstrateNilVsEmpty() {
	fmt.Println("\n--- nil vs empty ---")

	// nil slice
	var s1 []int
	fmt.Printf("nil slice: %v, len=%d, cap=%d, s1==nil: %v\n",
		s1, len(s1), cap(s1), s1 == nil)

	// empty slice（方式1）
	s2 := []int{}
	fmt.Printf("empty slice 1: %v, len=%d, cap=%d, s2==nil: %v\n",
		s2, len(s2), cap(s2), s2 == nil)

	// empty slice（方式2）
	s3 := make([]int, 0)
	fmt.Printf("empty slice 2: %v, len=%d, cap=%d, s3==nil: %v\n",
		s3, len(s3), cap(s3), s3 == nil)

	// 都可以 append
	s1 = append(s1, 1)
	s2 = append(s2, 2)
	s3 = append(s3, 3)
	fmt.Printf("append 后: s1=%v, s2=%v, s3=%v\n", s1, s2, s3)

	// 区别：JSON 序列化
	// nil slice -> null
	// empty slice -> []
}

// demonstrateNilSlice 演示 nil slice
func demonstrateNilSlice() {
	fmt.Println("\n--- nil slice ---")

	var s []int
	fmt.Printf("nil slice: %v\n", s)

	// nil slice 可以 range（不执行）
	for i, v := range s {
		fmt.Printf("  [%d] = %d\n", i, v)
	}

	// nil slice 可以 append
	s = append(s, 1, 2, 3)
	fmt.Printf("append 后: %v\n", s)
}

// demonstrateEmptySlice 演示 empty slice
func demonstrateEmptySlice() {
	fmt.Println("\n--- empty slice ---")

	// 创建 empty slice
	s := make([]int, 0)
	fmt.Printf("empty slice: %v\n", s)

	// empty slice 可以 append
	s = append(s, 1, 2, 3)
	fmt.Printf("append 后: %v\n", s)

	// 实际应用：返回空结果
	result := findUsers("")
	if result == nil {
		fmt.Println("结果: nil（未初始化）")
	} else if len(result) == 0 {
		fmt.Println("结果: empty（已初始化但无数据）")
	}
}

// findUsers 查找用户（演示返回值）
func findUsers(query string) []string {
	if query == "" {
		return nil // 返回 nil 表示未找到  ？？ 应该是查找有问题
	}
	return []string{} // 返回 empty 表示已查找但无结果
}
