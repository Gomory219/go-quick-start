package main

import "fmt"

func main() {
	fmt.Println("=== 切片示例 ===")

	demonstrateSliceBasic()
	demonstrateSliceAppend()
	demonstrateSliceCapacity()
	demonstrateSliceSharing()
}

// demonstrateSliceBasic 演示切片基本用法
// 切片是数组的抽象，是 Go 最常用的集合类型
func demonstrateSliceBasic() {
	fmt.Println("\n--- 切片基本用法 ---")

	// 方式1：nil slice
	var s1 []int
	fmt.Printf("nil slice: %v, len=%d, cap=%d\n", s1, len(s1), cap(s1))

	// 方式2：字面量
	s2 := []int{1, 2, 3}
	fmt.Printf("字面量: %v, len=%d, cap=%d\n", s2, len(s2), cap(s2))

	// 方式3：make（指定长度和容量）
	s3 := make([]int, 5)      // len=5, cap=5
	s4 := make([]int, 5, 10)  // len=5, cap=10
	fmt.Printf("make([]int, 5): %v, len=%d, cap=%d\n", s3, len(s3), cap(s3))
	fmt.Printf("make([]int, 5, 10): %v, len=%d, cap=%d\n", s4, len(s4), cap(s4))

	// 方式4：从数组创建
	arr := [5]int{1, 2, 3, 4, 5}
	s5 := arr[1:4]  // [2 3 4]
	fmt.Printf("从数组创建: %v\n", s5)
}

// demonstrateSliceAppend 演示 append 操作
// append 可能触发扩容，返回新切片
func demonstrateSliceAppend() {
	fmt.Println("\n--- append 操作 ---")

	s := []int{1, 2, 3}
	fmt.Printf("原始: %v, len=%d, cap=%d\n", s, len(s), cap(s))

	// append 单个元素
	s = append(s, 4)
	fmt.Printf("append 4: %v, len=%d, cap=%d\n", s, len(s), cap(s))

	// append 多个元素
	s = append(s, 5, 6)
	fmt.Printf("append 5,6: %v, len=%d, cap=%d\n", s, len(s), cap(s))

	// append 另一个切片
	s2 := []int{7, 8}
	s = append(s, s2...)
	fmt.Printf("append 切片: %v, len=%d, cap=%d\n", s, len(s), cap(s))

	// ⚠️ 重要：append 可能返回新切片
	// 如果容量不够，会创建新数组并复制
}

// demonstrateSliceCapacity 演示容量和扩容
// 理解容量有助于优化性能
func demonstrateSliceCapacity() {
	fmt.Println("\n--- 容量和扩容 ---")

	// 初始容量为 0
	s := make([]int, 0)
	fmt.Printf("初始: len=%d, cap=%d\n", len(s), cap(s))

	// 追加元素，观察容量变化
	for i := 0; i < 10; i++ {
		oldCap := cap(s)
		s = append(s, i)
		newCap := cap(s)
		if newCap != oldCap {
			fmt.Printf("扩容: len=%d, cap=%d -> %d\n", len(s), oldCap, newCap)
		}
	}

	// Go 的扩容策略：
	// - 容量 < 1024：翻倍
	// - 容量 >= 1024：增长 25%
}

// demonstrateSliceSharing 演示切片共享底层数组
// ⚠️ 注意：切片可能共享底层数组
func demonstrateSliceSharing() {
	fmt.Println("\n--- 切片共享 ---")

	// 原始切片
	s1 := []int{1, 2, 3, 4, 5}
	fmt.Printf("s1: %v\n", s1)

	// 创建子切片（共享底层数组）
	s2 := s1[1:4]  // [2 3 4]
	fmt.Printf("s2 = s1[1:4]: %v\n", s2)

	// 修改 s2 会影响 s1
	s2[0] = 99
	fmt.Printf("修改 s2[0] = 99 后:\n")
	fmt.Printf("  s1: %v\n", s1)  // [1 99 3 4 5]
	fmt.Printf("  s2: %v\n", s2)  // [99 3 4]

	// ✅ 避免共享：使用 copy
	s3 := make([]int, len(s1))
	copy(s3, s1)
	s3[0] = 999
	fmt.Printf("copy 后修改 s3[0]:\n")
	fmt.Printf("  s1: %v\n", s1)  // 不变
	fmt.Printf("  s3: %v\n", s3)  // [999 99 3 4 5]
}
