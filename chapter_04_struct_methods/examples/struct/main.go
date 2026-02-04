package main

import "fmt"

func main() {
	fmt.Println("=== 结构体定义示例 ===")

	demonstrateBasicStruct()
	demonstrateStructInitialization()
	demonstrateAnonymousStruct()
	demonstrateNestedStruct()
}

// demonstrateBasicStruct 演示基本结构体定义
// Go 的结构体类似于 Java 的类，但只有数据，没有方法（方法在包内定义）
func demonstrateBasicStruct() {
	fmt.Println("\n--- 基本结构体 ---")

	// 定义结构体
	type User struct {
		ID    int
		Name  string
		Email string
	}

	// 方式1：字面量初始化（推荐）
	user1 := User{
		ID:    1,
		Name:  "Alice",
		Email: "alice@example.com",
	}
	fmt.Printf("用户1: %+v\n", user1)

	// 方式2：按顺序初始化（不推荐，容易出错）
	user2 := User{2, "Bob", "bob@example.com"}
	fmt.Printf("用户2: %+v\n", user2)

	// 方式3：部分初始化（未指定字段为零值）
	user3 := User{
		Name: "Charlie",
	}
	fmt.Printf("用户3: %+v\n", user3)  // ID=0, Email=""

	// 对比 Java：
	// Java 需要构造函数：
	// User user = new User(1, "Alice", "alice@example.com");
	// 或
	// User user = new User();
	// user.setId(1);
	// user.setName("Alice");
}

// demonstrateStructInitialization 演示结构体初始化
func demonstrateStructInitialization() {
	fmt.Println("\n--- 结构体初始化 ---")

	type Point struct {
		X, Y int  // 相同类型可以合并
	}

	// 零值初始化
	var p1 Point
	fmt.Printf("零值 Point: %+v\n", p1)  // {X:0, Y:0}

	// 使用 new（返回指针）
	p2 := new(Point)
	fmt.Printf("new(Point): %+v\n", p2)  // &{X:0, Y:0}

	// 工厂函数模式（推荐）
	p3 := NewPoint(10, 20)
	fmt.Printf("NewPoint(10, 20): %+v\n", p3)
}

// NewPoint 工厂函数（类似 Java 的构造函数）
func NewPoint(x, y int) *Point {
	return &Point{X: x, Y: y}
}

// Point 结构体定义
type Point struct {
	X, Y int
}

// demonstrateAnonymousStruct 演示匿名结构体
// 匿名结构体用于临时数据结构，不需要类型名
func demonstrateAnonymousStruct() {
	fmt.Println("\n--- 匿名结构体 ---")

	// 定义并初始化匿名结构体
	config := struct {
		Host string
		Port int
		SSL  bool
	}{
		Host: "localhost",
		Port: 8080,
		SSL:  false,
	}
	fmt.Printf("配置: %+v\n", config)

	// 实际应用：JSON 解析临时结构
	jsonData := struct {
		Status  string `json:"status"`
		Message string `json:"message"`
	}{
		Status:  "success",
		Message: "操作成功",
	}
	fmt.Printf("JSON 数据: %+v\n", jsonData)
}

// demonstrateNestedStruct 演示嵌套结构体
func demonstrateNestedStruct() {
	fmt.Println("\n--- 嵌套结构体 ---")

	type Address struct {
		Street string
		City  string
	}

	type Person struct {
		Name    string
		Age     int
		Address Address  // 嵌套结构体
	}

	person := Person{
		Name: "Alice",
		Age:  25,
		Address: Address{
			Street: "123 Main St",
			City:   "Beijing",
		},
	}
	fmt.Printf("人员: %+v\n", person)
	fmt.Printf("地址: %s, %s\n", person.Address.Street, person.Address.City)
}
