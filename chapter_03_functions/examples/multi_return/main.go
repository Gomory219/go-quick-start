package main

import (
	"fmt"
	"math"
)

func main() {
	fmt.Println("=== 多返回值示例 ===")

	demonstrateBasicMultiReturn()
	demonstrateErrorHandling()
	demonstrateMultipleValues()
	demonstrateIgnoreReturnValue()
}

// demonstrateBasicMultiReturn 演示基本的多返回值
// Go 的多返回值是语言特性，不需要包装类
func demonstrateBasicMultiReturn() {
	fmt.Println("\n--- 基本多返回值 ---")

	// 返回两个值
	quotient, remainder := divide(17, 5)
	fmt.Printf("17 / 5 = %d ... %d\n", quotient, remainder)

	// 返回三个值
	min, max, avg := stats([]int{10, 20, 30, 40, 50})
	fmt.Printf("最小值: %d, 最大值: %d, 平均值: %.2f\n", min, max, avg)

	// 对比 Java：需要创建包装类
	// public class DivisionResult {
	//     private int quotient;
	//     private int remainder;
	//     // getters, setters...
	// }
	// DivisionResult result = divide(17, 5);
}

// divide 返回商和余数
func divide(a, b int) (int, int) {
	return a / b, a % b
}

// stats 返回统计信息（最小值、最大值、平均值）
func stats(numbers []int) (int, int, float64) {
	if len(numbers) == 0 {
		return 0, 0, 0
	}

	min := numbers[0]
	max := numbers[0]
	sum := 0

	for _, n := range numbers {
		if n < min {
			min = n
		}
		if n > max {
			max = n
		}
		sum += n
	}

	avg := float64(sum) / float64(len(numbers))
	return min, max, avg
}

// demonstrateErrorHandling 演示错误处理（Go 的标准模式）
// Go 的错误处理：返回 (result, error)
func demonstrateErrorHandling() {
	fmt.Println("\n--- 错误处理模式 ---")

	// 成功的情况
	result, err := safeDivide(10, 2)
	if err != nil {
		fmt.Printf("错误: %v\n", err)
	} else {
		fmt.Printf("10 / 2 = %.2f\n", result)
	}

	// 错误的情况
	result2, err2 := safeDivide(10, 0)
	if err2 != nil {
		fmt.Printf("错误: %v\n", err2)
	} else {
		fmt.Printf("结果: %.2f\n", result2)
	}

	// 这是 Go 的标准错误处理模式
	// 对比 Java：使用异常
	// try {
	//     double result = divide(10, 0);
	// } catch (ArithmeticException e) {
	//     System.out.println("错误: " + e.getMessage());
	// }
}

// safeDivide 安全除法（返回错误）
func safeDivide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("除数不能为0")
	}
	return a / b, nil
}

// demonstrateMultipleValues 演示返回多个不同类型的值
func demonstrateMultipleValues() {
	fmt.Println("\n--- 多类型返回值 ---")

	// 返回字符串、整数、布尔值
	name, age, isActive := getUserInfo(1)
	fmt.Printf("用户信息: 姓名=%s, 年龄=%d, 活跃=%v\n", name, age, isActive)

	// 返回坐标和距离
	x, y, distance := getPointAndDistance(0, 0, 3, 4)
	fmt.Printf("坐标: (%d, %d), 距离原点: %.2f\n", x, y, distance)
}

// getUserInfo 模拟获取用户信息
func getUserInfo(userID int) (string, int, bool) {
	// 模拟数据
	users := map[int]struct {
		name     string
		age      int
		isActive bool
	}{
		1: {"张三", 25, true},
		2: {"李四", 30, false},
	}

	if user, ok := users[userID]; ok {
		return user.name, user.age, user.isActive
	}
	return "未知", 0, false
}

// getPointAndDistance 返回坐标和距离
func getPointAndDistance(x1, y1, x2, y2 int) (int, int, float64) {
	dx := float64(x2 - x1)
	dy := float64(y2 - y1)
	distance := math.Sqrt(dx*dx + dy*dy)
	return x2, y2, distance
}

// demonstrateIgnoreReturnValue 演示忽略返回值
// 使用 _ 忽略不需要的返回值
func demonstrateIgnoreReturnValue() {
	fmt.Println("\n--- 忽略返回值 ---")

	// 只关心商，忽略余数
	quotient, _ := divide(17, 5)
	fmt.Printf("只关心商: %d\n", quotient)

	// 只关心错误
	_, err := safeDivide(10, 0)
	if err != nil {
		fmt.Printf("只检查错误: %v\n", err)
	}

	// ⚠️ 注意：不能完全忽略所有返回值
	// divide(17, 5)  // 编译错误：必须使用返回值

	// ✅ 正确：明确忽略
	_, _ = divide(17, 5)
}
