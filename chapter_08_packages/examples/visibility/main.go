package main

import (
    "fmt"
    "math"
)

// 演示 Go 的可见性控制
//
// Go 的可见性规则非常简单：
// - 首字母大写 = 导出 (public)，可以被其他包访问
// - 首字母小写 = 不导出 (private)，只能在当前包内访问
//
// 与 Java 对比：
// Java 使用 public/private/protected 关键字
// Go 使用首字母大小写约定

func main() {
    fmt.Println("=== 可见性控制演示 ===\n")

    demonstrateExportedTypes()
    demonstrateExportedFields()
    demonstrateExportedMethods()
    demonstrateNestedVisibility()
}

// 演示导出类型
func demonstrateExportedTypes() {
    fmt.Println("--- 导出类型演示 ---")

    // Point 是导出类型（首字母大写）
    p := Point{X: 3, Y: 4}
    fmt.Printf("Point: %+v\n", p)

    // 无法创建不导出类型的实例（在另一个包中）
    // point := point{x: 1, y: 2} // ❌ 编译错误：point 是私有的

    fmt.Println()
}

// 演示导出字段
func demonstrateExportedFields() {
    fmt.Println("--- 导出字段演示 ---")

    user := User{
        Name:  "张三",
        Age:   30,
        // email 是私有字段，不能在外部初始化
        // email: "zhangsan@example.com", // ❌ 编译错误
    }

    fmt.Printf("User: %+v\n", user)

    // 访问导出字段
    fmt.Printf("Name: %s\n", user.Name)
    fmt.Printf("Age: %d\n", user.Age)

    // 无法访问私有字段
    // fmt.Printf("Email: %s\n", user.email) // ❌ 编译错误

    fmt.Println()
}

// 演示导出方法
func demonstrateExportedMethods() {
    fmt.Println("--- 导出演示 ---")

    counter := NewCounter()

    // 调用导出方法
    counter.Increment()
    counter.Increment()
    counter.Increment()
    fmt.Printf("Count: %d\n", counter.GetValue())

    counter.Reset()
    fmt.Printf("Reset 后 Count: %d\n", counter.GetValue())

    // 无法调用私有方法
    // counter.internalReset() // ❌ 编译错误

    fmt.Println()
}

// 演示嵌套结构的可见性
func demonstrateNestedVisibility() {
    fmt.Println("--- 嵌套结构可见性演示 ---")

    employee := Employee{
        Name: "李四",
        User: User{
            Name: "李四",
            Age:  25,
        },
        Department: Department{
            Name:  "技术部",
            Level: 3,
            // code 是私有字段，无法初始化
        },
    }

    fmt.Printf("Employee: %+v\n", employee)

    // 访问嵌套结构体的导出字段
    fmt.Printf("Employee.Name: %s\n", employee.Name)
    fmt.Printf("User.Age: %d\n", employee.User.Age)
    fmt.Printf("Department.Name: %s\n", employee.Department.Name)

    // 无法访问嵌套结构体的私有字段
    // fmt.Printf("Department.code: %s\n", employee.Department.code) // ❌

    fmt.Println()
}

// ========== 定义演示用的类型 ==========

// Point 表示一个点
// 首字母大写，导出类型
type Point struct {
    X, Y float64 // 导出字段
}

// DistanceToOrigin 计算点到原点的距离
func (p Point) DistanceToOrigin() float64 {
    return math.Sqrt(p.X*p.X + p.Y*p.Y)
}

// point 表示一个私有点（小写开头）
type point struct {
    x, y float64 // 私有字段
}

// User 表示用户
type User struct {
    Name  string // 导出字段
    Age   int    // 导出字段
    email string // 私有字段（小写）
}

// SetEmail 设置邮箱（通过方法访问私有字段）
func (u *User) SetEmail(email string) {
    u.email = email
}

// GetEmail 获取邮箱
func (u *User) GetEmail() string {
    return u.email
}

// Counter 表示计数器
type Counter struct {
    count int // 私有字段
}

// NewCounter 创建新的计数器
// 工厂函数，用于创建实例
func NewCounter() *Counter {
    return &Counter{count: 0}
}

// Increment 增加计数
func (c *Counter) Increment() {
    c.count++
    c.internalCheckLimit() // 可以在包内调用私有方法
}

// GetValue 获取当前值
func (c *Counter) GetValue() int {
    return c.count
}

// Reset 重置计数器
func (c *Counter) Reset() {
    c.count = 0
}

// internalCheckLimit 内部检查限制（私有方法）
func (c *Counter) internalCheckLimit() {
    if c.count > 1000 {
        c.count = 1000
    }
}

// Department 表示部门
type Department struct {
    Name  string // 导出
    Level int    // 导出
    code  string // 私有，部门编码
}

// Employee 表示员工
type Employee struct {
    Name       string    // 导出
    User       User      // 嵌入导出类型
    Department Department // 嵌入导出类型
    manager    *point    // 嵌入私有类型
}
