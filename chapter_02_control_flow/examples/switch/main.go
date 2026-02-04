package main

import "fmt"

func main() {
	fmt.Println("=== switch 语句示例 ===")

	demonstrateExpressionSwitch()
	demonstrateNoExpressionSwitch()
	demonstrateTypeSwitch()
	demonstrateFallthrough()
	demonstrateMultipleValues()
}

// demonstrateExpressionSwitch 演示表达式 switch（类似 Java 的 switch）
// Go 的 switch 自动 break，不需要显式写 break
func demonstrateExpressionSwitch() {
	fmt.Println("\n--- 表达式 switch ---")

	score := 85

	switch score {
	case 90, 91, 92, 93, 94, 95, 96, 97, 98, 99, 100:
		fmt.Println("优秀")
	case 80, 81, 82, 83, 84, 85, 86, 87, 88, 89:
		fmt.Println("良好")
	case 70, 71, 72, 73, 74, 75, 76, 77, 78, 79:
		fmt.Println("及格")
	default:
		fmt.Println("不及格")
	}

	// 关键差异：Go 的 switch 自动 break
	// 对比 Java：
	// switch (score) {
	//     case 100:
	//         System.out.println("优秀");
	//         break;  // Java 必须显式 break
	//     case 90:
	//         System.out.println("良好");
	//         break;
	// }

	// Go 支持多值匹配（用逗号分隔）
	day := "Monday"
	switch day {
	case "Monday", "Tuesday", "Wednesday", "Thursday", "Friday":
		fmt.Println("工作日")
	case "Saturday", "Sunday":
		fmt.Println("周末")
	}
}

// demonstrateNoExpressionSwitch 演示无表达式 switch
// 无表达式的 switch 类似 if-else 链，但更清晰
func demonstrateNoExpressionSwitch() {
	fmt.Println("\n--- 无表达式 switch ---")

	x := 75

	// 无表达式的 switch：每个 case 是布尔表达式
	switch {
	case x > 100:
		fmt.Println("大于 100")
	case x > 50:
		fmt.Println("大于 50")
	case x > 0:
		fmt.Println("大于 0")
	default:
		fmt.Println("其他")
	}

	// 这种方式比 if-else 链更清晰
	// 对比 if-else：
	// if x > 100 {
	//     fmt.Println("大于 100")
	// } else if x > 50 {
	//     fmt.Println("大于 50")
	// } else {
	//     fmt.Println("其他")
	// }
}

// demonstrateTypeSwitch 演示类型 switch（Go 特有）
// 类型 switch 用于判断接口值的实际类型
func demonstrateTypeSwitch() {
	fmt.Println("\n--- 类型 switch ---")

	// 类型 switch 用于 interface{} 类型
	var i interface{} = "hello"

	switch v := i.(type) {
	case int:
		fmt.Printf("整数类型: %d\n", v)
	case string:
		fmt.Printf("字符串类型: %s\n", v)
	case bool:
		fmt.Printf("布尔类型: %v\n", v)
	default:
		fmt.Printf("未知类型: %T\n", v)
	}

	// 实际应用：处理多种类型的输入
	processValue(42)
	processValue("world")
	processValue(true)
	processValue(3.14)
}

// processValue 演示类型 switch 的实际应用
func processValue(v interface{}) {
	switch val := v.(type) {
	case int:
		fmt.Printf("  处理整数: %d * 2 = %d\n", val, val*2)
	case string:
		fmt.Printf("  处理字符串: %v 长度 = %d\n", val, len(val))
	case bool:
		fmt.Printf("  处理布尔: %v 取反 = %v\n", val, !val)
	default:
		fmt.Printf("  无法处理类型: %T\n", val)
	}
}

// demonstrateFallthrough 演示 fallthrough
// Go 默认不 fallthrough，需要时显式声明
func demonstrateFallthrough() {
	fmt.Println("\n--- fallthrough 示例 ---")

	x := 2

	switch x {
	case 1:
		fmt.Println("是 1")
		fallthrough // 显式声明继续执行下一个 case
	case 2:
		fmt.Println("是 2")
		// 这里没有 fallthrough，所以自动 break
	case 3:
		fmt.Println("是 3")
	}

	// 输出：
	// 是 2
	// （因为 x=2，匹配 case 2，然后自动 break）

	// 如果 case 1 有 fallthrough：
	x = 1
	switch x {
	case 1:
		fmt.Println("是 1")
		fallthrough
	case 2:
		fmt.Println("是 2")
	case 3:
		fmt.Println("是 3")
	}
	// 输出：
	// 是 1
	// 是 2
	// （因为 fallthrough，继续执行 case 2）

	// ⚠️ 注意：fallthrough 必须显式声明
	// 这是 Go 的设计哲学：默认安全，显式控制
}

// demonstrateMultipleValues 演示多值匹配
func demonstrateMultipleValues() {
	fmt.Println("\n--- 多值匹配 ---")

	status := "pending"

	switch status {
	case "pending", "processing":
		fmt.Println("进行中")
	case "completed", "success":
		fmt.Println("成功")
	case "failed", "error":
		fmt.Println("失败")
	default:
		fmt.Println("未知状态")
	}

	// 多值匹配让代码更简洁
	// 对比多个 case：
	// case "pending":
	//     fmt.Println("进行中")
	// case "processing":
	//     fmt.Println("进行中")
	// 可以合并为一个 case
	// 实际应用：HTTP 状态码分组
	httpCode := 404
	switch httpCode {
	case 200, 201, 204:
		fmt.Println("成功")
	case 400, 401, 403, 404:
		fmt.Println("客户端错误")
	case 500, 502, 503:
		fmt.Println("服务器错误")
	default:
		fmt.Println("其他")
	}
}
