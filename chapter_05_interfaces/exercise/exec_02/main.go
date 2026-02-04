package main

import "fmt"

// 练习2：隐式实现

// 题目描述：
// 定义一个"可比较"接口，让不同类型隐式实现。
// 要求：
// 1. 定义 Comparable 接口（Compare(other interface{}) int）
//    - 返回负数表示小于
//    - 返回 0 表示等于
//    - 返回正数表示大于
// 2. 实现 Int 类型（type Int int）
// 3. 实现 String 类型（type MyString string）
// 4. 编写函数 max(a, b Comparable) Comparable，返回较大值

// TODO: 定义 Comparable 接口
type Comparable interface {
	// 在这里定义方法
}

// TODO: 定义 Int 类型
type Int int

// TODO: 实现 Int 的 Compare 方法
func (i Int) Compare(other interface{}) int {
	// 在这里实现
	// 提示：使用类型断言获取 other 的实际类型
	return 0
}

// TODO: 定义 MyString 类型
type MyString string

// TODO: 实现 MyString 的 Compare 方法
func (s MyString) Compare(other interface{}) int {
	// 在这里实现
	return 0
}

// TODO: 实现 max 函数
func max(a, b Comparable) Comparable {
	// 在这里实现
	// 提示：使用 Compare 方法比较
	return nil
}

func main() {
	fmt.Println("=== 练习2：隐式实现 ===")

	a := Int(10)
	b := Int(20)
	result := max(a, b)
	fmt.Printf("max(%d, %d) = %v\n", a, b, result)

	s1 := MyString("apple")
	s2 := MyString("banana")
	result2 := max(s1, s2)
	fmt.Printf("max(%s, %s) = %v\n", s1, s2, result2)
}
