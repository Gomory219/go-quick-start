package main

import "fmt"

func main() {
	fmt.Println("=== 方法示例 ===")

	demonstrateValueReceiver()
	demonstratePointerReceiver()
	demonstrateMethodCall()
}

// demonstrateValueReceiver 演示值接收者
// 值接收者：方法调用时复制结构体
func demonstrateValueReceiver() {
	fmt.Println("\n--- 值接收者 ---")

	counter := Counter{value: 10}
	fmt.Printf("初始值: %d\n", counter.value)

	// 调用值接收者方法
	counter.IncrementByValue()
	fmt.Printf("调用值接收者后: %d\n", counter.value)  // 仍然是 10（未改变）

	// 值接收者的使用场景：不可变操作
	point := Point{X: 3, Y: 4}
	distance := point.Distance()
	fmt.Printf("点 (%d, %d) 到原点的距离: %.2f\n", point.X, point.Y, distance)
}

// Counter 计数器结构体
type Counter struct {
	value int
}

// IncrementByValue 值接收者方法
// ⚠️ 注意：值接收者无法修改原值
func (c Counter) IncrementByValue() {
	c.value++  // 只修改副本，原值不变
	fmt.Printf("  方法内值: %d\n", c.value)
}

// Point 点结构体
type Point struct {
	X, Y int
}

// Distance 计算到原点的距离（值接收者，因为不需要修改）
func (p Point) Distance() float64 {
	return float64(p.X*p.X + p.Y*p.Y)
}

// demonstratePointerReceiver 演示指针接收者
// 指针接收者：方法调用时传递指针，可以修改原值
func demonstratePointerReceiver() {
	fmt.Println("\n--- 指针接收者 ---")

	counter := Counter{value: 10}
	fmt.Printf("初始值: %d\n", counter.value)

	// 调用指针接收者方法
	counter.IncrementByPointer()  // Go 自动取地址
	fmt.Printf("调用指针接收者后: %d\n", counter.value)  // 11（已改变）

	// 指针接收者的使用场景：需要修改原值
	point := Point{X: 3, Y: 4}
	point.Move(1, 1)
	fmt.Printf("移动后: (%d, %d)\n", point.X, point.Y)  // (4, 5)
}

// IncrementByPointer 指针接收者方法
// ✅ 正确：指针接收者可以修改原值
func (c *Counter) IncrementByPointer() {
	c.value++  // 修改原值
	fmt.Printf("  方法内值: %d\n", c.value)
}

// Move 移动点（指针接收者，因为需要修改）
func (p *Point) Move(dx, dy int) {
	p.X += dx
	p.Y += dy
}

// demonstrateMethodCall 演示方法调用的语法糖
// Go 提供了语法糖，让方法调用更方便
func demonstrateMethodCall() {
	fmt.Println("\n--- 方法调用语法糖 ---")

	// 值类型调用方法
	point1 := Point{X: 1, Y: 2}
	point1.Move(1, 1)  // ✅ 可以：Go 自动取地址
	fmt.Printf("值类型调用指针方法: (%d, %d)\n", point1.X, point1.Y)

	// 指针类型调用方法
	point2 := &Point{X: 3, Y: 4}
	distance := point2.Distance()  // ✅ 可以：Go 自动解引用
	fmt.Printf("指针类型调用值方法: %.2f\n", distance)

	// 实际应用：链式调用
	user := NewUser("Alice")
	user.SetAge(25).SetEmail("alice@example.com")
	fmt.Printf("用户: %+v\n", user)
}

// User 用户结构体
type User struct {
	Name  string
	Age   int
	Email string
}

// NewUser 工厂函数
func NewUser(name string) *User {
	return &User{Name: name}
}

// SetAge 设置年龄（返回指针，支持链式调用）
func (u *User) SetAge(age int) *User {
	u.Age = age
	return u
}

// SetEmail 设置邮箱（返回指针，支持链式调用）
func (u *User) SetEmail(email string) *User {
	u.Email = email
	return u
}
