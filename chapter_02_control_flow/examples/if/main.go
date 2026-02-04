package main

import "fmt"

func main() {
	fmt.Println("=== if 条件语句示例 ===")

	demonstrateBasicIf()
	demonstrateIfWithInit()
	demonstrateIfElse()
	demonstrateNestedIf()
}

// demonstrateBasicIf 演示基本的 if 语句
// Go 的 if 不需要括号，这是 Go 的设计哲学：减少语法噪音
func demonstrateBasicIf() {
	fmt.Println("\n--- 基本 if 语句 ---")

	x := 10
	y := 20

	// Go 的 if 不需要括号（与 Java 不同）
	if x > y {
		fmt.Printf("%d > %d\n", x, y)
	} else {
		fmt.Printf("%d <= %d\n", x, y)
	}

	// 对比 Java：
	// if (x > y) {
	//     System.out.println(x + " > " + y);
	// } else {
	//     System.out.println(x + " <= " + y);
	// }
}

// demonstrateIfWithInit 演示 if 的初始化语句
// 这是 Go 的特色功能：在条件判断前执行初始化，减少作用域污染
func demonstrateIfWithInit() {
	fmt.Println("\n--- if 初始化语句 ---")

	// 方式1：初始化 + 条件判断（推荐写法）
	// err 只在 if 块内有效，不会污染外部作用域
	if err := simulateError(false); err != nil {
		fmt.Printf("发生错误: %v\n", err)
	} else {
		fmt.Println("操作成功")
	}
	// err 在这里不可访问（编译错误）
	// fmt.Println(err)  // ❌ undefined: err

	// 方式2：初始化返回 true/false
	if ok := checkPermission("admin"); ok {
		fmt.Println("权限验证通过")
	}

	// 方式3：初始化多个变量
	if x, y := getTwoValues(); x > y {
		fmt.Printf("x(%d) > y(%d)\n", x, y)
	}

	// 对比 Java：必须在外部声明变量
	// Error err = doSomething();
	// if (err != null) {
	//     // err 在整个函数作用域都可见，可能造成命名冲突
	// }

	// 实际应用：错误处理（Go 的常见模式）
	if data, err := fetchData(); err != nil {
		fmt.Printf("获取数据失败: %v\n", err)
		return
	} else {
		fmt.Printf("获取数据成功: %v\n", data)
	}
}

// simulateError 模拟一个可能返回错误的函数
func simulateError(shouldError bool) error {
	if shouldError {
		return fmt.Errorf("模拟错误")
	}
	return nil
}

// checkPermission 模拟权限检查
func checkPermission(role string) bool {
	return role == "admin"
}

// getTwoValues 返回两个值
func getTwoValues() (int, int) {
	return 10, 20
}

// fetchData 模拟数据获取（返回数据和错误）
func fetchData() (string, error) {
	return "用户数据", nil
}

// demonstrateIfElse 演示 if-else 链
func demonstrateIfElse() {
	fmt.Println("\n--- if-else 链 ---")

	score := 85

	if score >= 90 {
		fmt.Println("优秀")
	} else if score >= 80 {
		fmt.Println("良好")
	} else if score >= 60 {
		fmt.Println("及格")
	} else {
		fmt.Println("不及格")
	}

	// 注意：Go 的 else if 写法
	// 对比 Java：
	// if (score >= 90) {
	//     System.out.println("优秀");
	// } else if (score >= 80) {
	//     System.out.println("良好");
	// }
}

// demonstrateNestedIf 演示嵌套 if
func demonstrateNestedIf() {
	fmt.Println("\n--- 嵌套 if ---")

	age := 25
	hasLicense := true

	if age >= 18 {
		if hasLicense {
			fmt.Println("可以开车")
		} else {
			fmt.Println("年龄够但没驾照")
		}
	} else {
		fmt.Println("年龄不够")
	}
}
