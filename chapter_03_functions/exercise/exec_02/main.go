package main

import (
	"fmt"
	"math"
)

// 练习2：多返回值

// 题目描述：
// 编写一个函数，计算二次方程的根。
// 要求：
// 1. 函数签名：func solveQuadratic(a, b, c float64) (x1, x2 float64, hasSolution bool)
// 2. 如果判别式 < 0，返回 hasSolution = false
// 3. 使用命名返回值

// TODO: 实现 solveQuadratic 函数
func solveQuadratic(a, b, c float64) (x1, x2 float64, hasSolution bool) {
	// 在这里实现你的代码
	// 提示：
	// - 判别式：discriminant = b*b - 4*a*c
	// - 如果 discriminant < 0，返回 hasSolution = false
	// - 否则：x1 = (-b + sqrt(discriminant)) / (2*a)
	//            x2 = (-b - sqrt(discriminant)) / (2*a)
	// - 使用 math.Sqrt 计算平方根
	var delta float64 = b*b - 4*a*c
	hasSolution = delta >= 0
	if !hasSolution {
		return
	}
	x1 = (-b + math.Sqrt(delta)) / (2 * a)
	x2 = (-b - math.Sqrt(delta)) / (2 * a)

	return
}

func main() {
	fmt.Println("=== 练习2：多返回值 ===")

	testCases := []struct {
		a          float64
		b          float64
		c          float64
		hasSol     bool
		expectedX1 float64
		expectedX2 float64
	}{
		{1, -5, 6, true, 3.0, 2.0},  // x^2 - 5x + 6 = 0
		{1, 2, 1, true, -1.0, -1.0}, // x^2 + 2x + 1 = 0
		{1, 1, 1, false, 0, 0},      // 无实数解
	}

	for _, tc := range testCases {
		x1, x2, hasSol := solveQuadratic(tc.a, tc.b, tc.c)
		status := "✅"

		if hasSol != tc.hasSol {
			status = "❌"
		} else if hasSol {
			// 允许小的浮点误差
			if math.Abs(x1-tc.expectedX1) > 0.01 || math.Abs(x2-tc.expectedX2) > 0.01 {
				status = "❌"
			}
		}

		fmt.Printf("%s 方程 %.1fx^2 + %.1fx + %.1f = 0\n",
			status, tc.a, tc.b, tc.c)
		if hasSol {
			fmt.Printf("   解: x1=%.2f, x2=%.2f\n", x1, x2)
		} else {
			fmt.Printf("   无实数解\n")
		}
	}
}
