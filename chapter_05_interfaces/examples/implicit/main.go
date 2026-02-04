package main

import "fmt"

func main() {
	fmt.Println("=== 隐式实现示例 ===")

	demonstrateImplicitImplementation()
	demonstrateDuckTyping()
	demonstrateThirdPartyIntegration()
}

// demonstrateImplicitImplementation 演示隐式实现
// Go 的接口实现是隐式的，不需要显式声明
func demonstrateImplicitImplementation() {
	fmt.Println("\n--- 隐式实现 ---")

	// 定义接口
	type Stringer interface {
		String() string
	}

	// 任何有 String() 方法的类型都实现了 Stringer
	type Person struct {
		Name string
		Age  int
	}

	func (p Person) String() string {
		return fmt.Sprintf("%s (%d岁)", p.Name, p.Age)
	}

	type Product struct {
		Name  string
		Price float64
	}

	func (p Product) String() string {
		return fmt.Sprintf("%s - ¥%.2f", p.Name, p.Price)
	}

	// 都可以作为 Stringer 使用
	var s Stringer
	s = Person{Name: "Alice", Age: 25}
	fmt.Println(s.String())

	s = Product{Name: "Go Book", Price: 59.99}
	fmt.Println(s.String())

	// 对比 Java：
	// interface Stringer {
	//     String string();
	// }
	// class Person implements Stringer { ... }
	// class Product implements Stringer { ... }
}

// Stringer 接口
type Stringer interface {
	String() string
}

// Person 实现 Stringer（隐式）
type Person struct {
	Name string
	Age  int
}

func (p Person) String() string {
	return fmt.Sprintf("%s (%d岁)", p.Name, p.Age)
}

// Product 实现 Stringer（隐式）
type Product struct {
	Name  string
	Price float64
}

func (p Product) String() string {
	return fmt.Sprintf("%s - ¥%.2f", p.Name, p.Price)
}

// demonstrateDuckTyping 演示鸭子类型
// "如果它走起来像鸭子，叫起来像鸭子，那它就是鸭子"
func demonstrateDuckTyping() {
	fmt.Println("\n--- 鸭子类型 ---")

	// 定义接口
	type Flyer interface {
		Fly() string
	}

	// 不同的类型，只要有 Fly() 方法，就实现了 Flyer
	type Bird struct {
		Name string
	}

	func (b Bird) Fly() string {
		return fmt.Sprintf("%s 在飞", b.Name)
	}

	type Airplane struct {
		Model string
	}

	func (a Airplane) Fly() string {
		return fmt.Sprintf("%s 在飞行", a.Model)
	}

	// 都可以作为 Flyer 使用
	flyers := []Flyer{
		Bird{Name: "麻雀"},
		Airplane{Model: "Boeing 737"},
	}

	for _, f := range flyers {
		fmt.Println(f.Fly())
	}
}

// Flyer 接口
type Flyer interface {
	Fly() string
}

// Bird 实现 Flyer
type Bird struct {
	Name string
}

func (b Bird) Fly() string {
	return fmt.Sprintf("%s 在飞", b.Name)
}

// Airplane 实现 Flyer
type Airplane struct {
	Model string
}

func (a Airplane) Fly() string {
	return fmt.Sprintf("%s 在飞行", a.Model)
}

// demonstrateThirdPartyIntegration 演示第三方库集成
// 可以为第三方库的类型实现接口，而不需要修改第三方代码
func demonstrateThirdPartyIntegration() {
	fmt.Println("\n--- 第三方库集成 ---")

	// 假设这是第三方库的类型
	type ThirdPartyType struct {
		Value int
	}

	// 我们可以为它实现接口，而不需要修改第三方代码
	func (t ThirdPartyType) String() string {
		return fmt.Sprintf("第三方类型: %d", t.Value)
	}

	// 现在可以当作 Stringer 使用
	var s Stringer = ThirdPartyType{Value: 42}
	fmt.Println(s.String())

	// 这是 Go 接口的强大之处：
	// - 不需要修改已有代码
	// - 可以为任何类型实现接口
	// - 解耦和灵活性
}

// ThirdPartyType 模拟第三方类型
type ThirdPartyType struct {
	Value int
}

func (t ThirdPartyType) String() string {
	return fmt.Sprintf("第三方类型: %d", t.Value)
}
