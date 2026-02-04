package main

import "fmt"

func main() {
	fmt.Println("=== 组合替代继承示例 ===")

	demonstrateEmbedding()
	demonstrateComposition()
	demonstrateOverride()
}

// demonstrateEmbedding 演示嵌入（Embedding）
// 嵌入是 Go 实现代码复用的方式，类似继承但本质是组合
func demonstrateEmbedding() {
	fmt.Println("\n--- 嵌入（Embedding）---")

	// 定义基础结构体
	engine := Engine{Power: 100}
	engine.Start()

	// Car 嵌入 Engine
	car := Car{
		Engine: Engine{Power: 150},
		Brand:  "Toyota",
	}
	car.Start()  // 直接调用嵌入的 Engine.Start()
	fmt.Printf("汽车品牌: %s, 功率: %d\n", car.Brand, car.Power)

	// 对比 Java：
	// Java 使用继承：
	// class Car extends Engine {
	//     String brand;
	// }
	// car.start();  // 继承的方法
}

// Engine 引擎结构体
type Engine struct {
	Power int
}

// Start 启动引擎
func (e Engine) Start() {
	fmt.Printf("引擎启动，功率: %d\n", e.Power)
}

// Car 汽车结构体（嵌入 Engine）
type Car struct {
	Engine  // 嵌入：Car 可以直接访问 Engine 的字段和方法
	Brand  string
}

// demonstrateComposition 演示组合
// Go 使用组合实现代码复用，比继承更灵活
func demonstrateComposition() {
	fmt.Println("\n--- 组合模式 ---")

	// 定义基础功能
	animal := Animal{Name: "Animal"}
	animal.Speak()

	// Dog 组合 Animal
	dog := Dog{
		Animal: Animal{Name: "Dog"},
		Breed: "Golden Retriever",
	}
	dog.Speak()        // 调用自己的方法
	dog.Animal.Speak()  // 显式调用嵌入的方法

	// 组合的优势：
	// 1. 可以选择性组合
	// 2. 避免继承的陷阱（如钻石继承）
	// 3. 依赖关系更清晰
}

// Animal 动物结构体
type Animal struct {
	Name string
}

// Speak 说话
func (a Animal) Speak() {
	fmt.Printf("%s 发出声音\n", a.Name)
}

// Dog 狗结构体（组合 Animal）
type Dog struct {
	Animal  // 嵌入 Animal
	Breed  string
}

// Speak 重写方法（类似 Java 的 @Override）
func (d Dog) Speak() {
	fmt.Printf("%s (%s) 叫: Woof!\n", d.Name, d.Breed)
}

// demonstrateOverride 演示方法重写
// Go 通过定义同名方法实现"重写"
func demonstrateOverride() {
	fmt.Println("\n--- 方法重写 ---")

	// 基础类
	shape := Shape{Name: "Shape"}
	fmt.Printf("面积: %.2f\n", shape.Area())

	// 派生类重写方法
	circle := Circle{
		Shape: Shape{Name: "Circle"},
		Radius: 5,
	}
	fmt.Printf("面积: %.2f\n", circle.Area())

	// 对比 Java：
	// class Shape {
	//     double area() { return 0; }
	// }
	// class Circle extends Shape {
	//     @Override
	//     double area() { return Math.PI * radius * radius; }
	// }
}

// Shape 形状结构体
type Shape struct {
	Name string
}

// Area 计算面积（基础实现）
func (s Shape) Area() float64 {
	return 0
}

// Circle 圆形结构体（组合 Shape）
type Circle struct {
	Shape
	Radius float64
}

// Area 计算面积（重写）
func (c Circle) Area() float64 {
	return 3.14159 * c.Radius * c.Radius
}

// 实际应用：Web 框架中的组合模式

// Handler 基础处理器
type Handler struct {
	Path string
}

func (h Handler) Handle() {
	fmt.Printf("处理路径: %s\n", h.Path)
}

// AuthHandler 认证处理器（组合 Handler）
type AuthHandler struct {
	Handler
	Token string
}

func (h AuthHandler) Handle() {
	fmt.Printf("认证处理: %s (Token: %s)\n", h.Path, h.Token)
	h.Handler.Handle()  // 调用基础处理
}
