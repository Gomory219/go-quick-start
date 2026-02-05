package main

import "fmt"

// 练习3：值接收者 vs 指针接收者

// 题目描述：
// 定义一个"矩形"结构体，实现计算面积和周长的方法。
// 要求：
// 1. 定义 Rectangle 结构体（Width, Height float64）
// 2. Area() float64：计算面积（思考：用值还是指针接收者？）
// 3. Perimeter() float64：计算周长（思考：用值还是指针接收者？）
// 4. Scale(factor float64)：按比例缩放（思考：用值还是指针接收者？）

// TODO: 定义 Rectangle 结构体
type Rectangle struct {
	// 在这里定义字段
	Width, Height float64
}

// TODO: 实现 Area 方法
// 提示：不需要修改原值，应该用值接收者还是指针接收者？
func (r Rectangle) Area() float64 {
	// 在这里实现
	return r.Height * r.Width
}

// TODO: 实现 Perimeter 方法
func (r Rectangle) Perimeter() float64 {
	// 在这里实现
	return 2 * (r.Height + r.Width)
}

// TODO: 实现 Scale 方法
// 提示：需要修改原值，应该用值接收者还是指针接收者？
func (r *Rectangle) Scale(factor float64) {
	// 在这里实现
	r.Height *= factor
	r.Width *= factor
}

func main() {
	fmt.Println("=== 练习3：值接收者 vs 指针接收者 ===")

	rect := Rectangle{Width: 10, Height: 5}
	fmt.Printf("原始矩形: %.1f x %.1f\n", rect.Width, rect.Height)
	fmt.Printf("面积: %.2f\n", rect.Area())
	fmt.Printf("周长: %.2f\n", rect.Perimeter())

	rect.Scale(2)
	fmt.Printf("缩放2倍后: %.1f x %.1f\n", rect.Width, rect.Height)
	fmt.Printf("新面积: %.2f\n", rect.Area())
}
