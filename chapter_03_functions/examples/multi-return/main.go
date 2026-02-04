package main

import (
	"fmt"
	"strconv"
)

func main() {
	fmt.Println("=== 多返回值示例 ===")

	demonstrateMultiReturn()
	demonstrateErrorHandling()
	demonstrateMultipleValues()
}

// demonstrateMultiReturn 演示多返回值的基本用法
// 多返回值是 Go 错误处理的基础
func demonstrateMultiReturn() {
	fmt.Println("\n--- 多返回值基本用法 ---")

	// 返回两个值：结果和错误
	result, err := divide(10, 2)
	if err != nil {
		fmt.Printf("错误: %v\n", err)
	} else {
		fmt.Printf("10 / 2 = %.2f\n", result)
	}

	// 错误情况
	result2, err2 := divide(10, 0)
	if err2 != nil {
		fmt.Printf("错误: %v\n", err2)
	} else {
		fmt.Printf("结果: %.2f\n", result2)
	}

	// 对比 Java：
	// Java 使用异常：
	// try {
	//     double result = divide(10, 2);
	// } catch (ArithmeticException e) {
	//     // 处理错误
	// }
}

// divide 返回两个值：结果和错误
// 这是 Go 的标准错误处理模式
func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("除数不能为0")
	}
	return a / b, nil
}

// demonstrateErrorHandling 演示 Go 的错误处理模式
// Go 的错误处理哲学：错误是值，不是异常
func demonstrateErrorHandling() {
	fmt.Println("\n--- 错误处理模式 ---")

	// 模式1：检查错误并返回
	if result, err := safeDivide(10, 2); err != nil {
		fmt.Printf("操作失败: %v\n", err)
	} else {
		fmt.Printf("操作成功: %.2f\n", result)
	}

	// 模式2：错误传播（类似 Java 的 throws）
	result, err := parseAndDivide("20", "4")
	if err != nil {
		fmt.Printf("解析失败: %v\n", err)
		return
	}
	fmt.Printf("解析成功: %.2f\n", result)

	// 模式3：忽略错误（不推荐，但有时需要）
	result2, _ := safeDivide(10, 2)
	fmt.Printf("忽略错误的结果: %.2f\n", result2)
}

// safeDivide 安全的除法运算
func safeDivide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("除数不能为0: %.2f / %.2f", a, b)
	}
	return a / b, nil
}

// parseAndDivide 解析字符串并除法
// 演示错误传播：将底层错误向上传递
func parseAndDivide(aStr, bStr string) (float64, error) {
	// 解析第一个参数
	a, err := strconv.ParseFloat(aStr, 64)
	if err != nil {
		return 0, fmt.Errorf("解析第一个参数失败: %w", err)
	}

	// 解析第二个参数
	b, err := strconv.ParseFloat(bStr, 64)
	if err != nil {
		return 0, fmt.Errorf("解析第二个参数失败: %w", err)
	}

	// 执行除法
	return safeDivide(a, b)
}

// demonstrateMultipleValues 演示返回多个值
// Go 可以返回任意数量的值
func demonstrateMultipleValues() {
	fmt.Println("\n--- 返回多个值 ---")

	// 返回三个值
	min, max, avg := statistics([]int{10, 20, 30, 40, 50})
	fmt.Printf("统计结果: 最小值=%d, 最大值=%d, 平均值=%.2f\n", min, max, avg)

	// 返回四个值
	name, age, active, err := getUserInfo(1)
	if err != nil {
		fmt.Printf("获取用户信息失败: %v\n", err)
	} else {
		fmt.Printf("用户信息: 姓名=%s, 年龄=%d, 活跃=%v\n", name, age, active)
	}

	// 实际应用：数据库查询返回多个字段
	id, name, email := queryUser(100)
	fmt.Printf("查询结果: ID=%d, 姓名=%s, 邮箱=%s\n", id, name, email)
}

// statistics 返回三个值：最小值、最大值、平均值
func statistics(numbers []int) (int, int, float64) {
	if len(numbers) == 0 {
		return 0, 0, 0
	}

	min := numbers[0]
	max := numbers[0]
	sum := 0

	for _, num := range numbers {
		if num < min {
			min = num
		}
		if num > max {
			max = num
		}
		sum += num
	}

	avg := float64(sum) / float64(len(numbers))
	return min, max, avg
}

// getUserInfo 返回四个值：姓名、年龄、是否活跃、错误
func getUserInfo(userID int) (string, int, bool, error) {
	// 模拟查询
	if userID <= 0 {
		return "", 0, false, fmt.Errorf("无效的用户ID: %d", userID)
	}

	// 模拟数据
	users := map[int]struct {
		name   string
		age    int
		active bool
	}{
		1: {"Alice", 25, true},
		2: {"Bob", 30, false},
	}

	user, exists := users[userID]
	if !exists {
		return "", 0, false, fmt.Errorf("用户不存在: %d", userID)
	}

	return user.name, user.age, user.active, nil
}

// queryUser 模拟数据库查询
func queryUser(userID int) (int, string, string) {
	// 模拟查询结果
	return userID, "Alice", "alice@example.com"
}
