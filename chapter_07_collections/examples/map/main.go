package main

import "fmt"

func main() {
	fmt.Println("=== Map 示例 ===")

	demonstrateMapBasic()
	demonstrateMapOperations()
	demonstrateMapIteration()
	demonstrateNilMap()
}

// demonstrateMapBasic 演示 Map 基本用法
// Map 是键值对集合，类似 Java 的 HashMap
func demonstrateMapBasic() {
	fmt.Println("\n--- Map 基本用法 ---")

	// 方式1：make
	m1 := make(map[string]int)
	m1["apple"] = 5
	m1["banana"] = 3
	fmt.Printf("make map: %v\n", m1)

	// 方式2：字面量
	m2 := map[string]int{
		"apple":  5,
		"banana": 3,
	}
	fmt.Printf("字面量: %v\n", m2)

	// 方式3：空 map
	m3 := map[string]int{}
	fmt.Printf("空 map: %v\n", m3)

	// 对比 Java：
	// Map<String, Integer> m = new HashMap<>();
	// m.put("apple", 5);
}

// demonstrateMapOperations 演示 Map 操作
func demonstrateMapOperations() {
	fmt.Println("\n--- Map 操作 ---")

	m := map[string]int{
		"apple":  5,
		"banana": 3,
	}

	// 读取
	value := m["apple"]
	fmt.Printf("m[\"apple\"] = %d\n", value)

	// 检查是否存在
	value, ok := m["orange"]
	if ok {
		fmt.Printf("orange 存在: %d\n", value)
	} else {
		fmt.Println("orange 不存在")
	}

	// 修改
	m["apple"] = 10
	fmt.Printf("修改后: %v\n", m)

	// 添加
	m["orange"] = 8
	fmt.Printf("添加后: %v\n", m)

	// 删除
	delete(m, "banana")
	fmt.Printf("删除后: %v\n", m)

	// 长度
	fmt.Printf("长度: %d\n", len(m))
}

// demonstrateMapIteration 演示 Map 遍历
// ⚠️ 注意：Map 的遍历顺序是随机的
func demonstrateMapIteration() {
	fmt.Println("\n--- Map 遍历 ---")

	m := map[string]int{
		"apple":  5,
		"banana": 3,
		"orange": 8,
	}

	// 遍历键值对
	fmt.Println("遍历键值对:")
	for k, v := range m {
		fmt.Printf("  %s: %d\n", k, v)
	}

	// 只要键
	fmt.Println("只要键:")
	for k := range m {
		fmt.Printf("  %s\n", k)
	}

	// 只要值
	fmt.Println("只要值:")
	for _, v := range m {
		fmt.Printf("  %d\n", v)
	}

	// ⚠️ 注意：遍历顺序是随机的
	// 如果需要有序，应该使用切片 + 排序
}

// demonstrateNilMap 演示 nil map
// ⚠️ 注意：nil map 可以读取但不能写入
func demonstrateNilMap() {
	fmt.Println("\n--- nil map ---")

	var m map[string]int  // nil map

	// ✅ 可以读取（返回零值）
	value := m["key"]
	fmt.Printf("nil map 读取: %d\n", value)

	// ✅ 可以检查是否存在
	_, ok := m["key"]
	fmt.Printf("nil map 检查: %v\n", ok)

	// ❌ 不能写入（panic）
	// m["key"] = 1  // panic: assignment to entry in nil map

	// ✅ 正确：先初始化
	m = make(map[string]int)
	m["key"] = 1
	fmt.Printf("初始化后写入: %v\n", m)
}
