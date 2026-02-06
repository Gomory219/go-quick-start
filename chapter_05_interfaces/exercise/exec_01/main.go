package main

import (
	"fmt"
	"math"
)

// 练习1：基本接口

// 题目描述：
// 定义一个 Shape 接口，包含 Area() float64 方法。
// 要求：
// 1. 定义 Shape 接口
// 2. 实现 Circle 和 Rectangle 结构体
// 3. 编写函数 calculateTotalArea(shapes []Shape) float64
// 4. 测试计算多个形状的总面积

// TODO: 定义 Shape 接口
type Shape interface {
	// 在这里定义方法
	Area() float64
}

// TODO: 定义 Circle 结构体
type Circle struct {
	// 在这里定义字段
	Radius float64
}

// TODO: 实现 Circle 的 Area 方法
func (c Circle) Area() float64 {
	// 在这里实现
	// 提示：面积 = π * r^2
	return math.Pi * c.Radius * c.Radius
}

// TODO: 定义 Rectangle 结构体
type Rectangle struct {
	// 在这里定义字段
	Width  float64
	Height float64
}

// TODO: 实现 Rectangle 的 Area 方法
func (r Rectangle) Area() float64 {
	// 在这里实现
	// 提示：面积 = 长 * 宽
	return r.Width * r.Height
}

// TODO: 实现 calculateTotalArea 函数
func calculateTotalArea(shapes []Shape) float64 {
	// 在这里实现
	// 提示：遍历 shapes，累加每个形状的面积
	var total float64 = 0
	for _, shape := range shapes {
		total += shape.Area()
	}
	return total
}

func main() {
	fmt.Println("=== 练习1：基本接口 ===")

	shapes := []Shape{
		Circle{Radius: 5},
		Rectangle{Width: 10, Height: 5},
		Circle{Radius: 3},
	}

	total := calculateTotalArea(shapes)
	fmt.Printf("总面积: %.2f\n", total)

	expected := 3.14159*5*5 + 10*5 + 3.14159*3*3
	if math.Abs(total-expected) < 0.01 {
		fmt.Println("✅ 测试通过")
	} else {
		fmt.Printf("❌ 期望: %.2f, 实际: %.2f\n", expected, total)
	}
}
