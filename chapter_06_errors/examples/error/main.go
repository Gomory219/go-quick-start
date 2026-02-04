package main

import (
	"errors"
	"fmt"
)

func main() {
	fmt.Println("=== error 接口示例 ===")

	demonstrateErrorInterface()
	demonstrateErrorCreation()
	demonstrateCustomError()
}

// demonstrateErrorInterface 演示 error 接口
// error 是 Go 的内置接口，任何实现了 Error() string 的类型都是错误
func demonstrateErrorInterface() {
	fmt.Println("\n--- error 接口 ---")

	// error 接口定义
	// type error interface {
	//     Error() string
	// }

	// 创建错误
	err := errors.New("这是一个错误")
	fmt.Printf("错误: %v\n", err)
	fmt.Printf("错误消息: %s\n", err.Error())

	// nil 错误表示成功
	var success error = nil
	if success == nil {
		fmt.Println("成功：没有错误")
	}

	// 对比 Java：
	// Java 使用异常：
	// throw new Exception("这是一个错误");
	// try {
	//     // ...
	// } catch (Exception e) {
	//     System.out.println(e.getMessage());
	// }
}

// demonstrateErrorCreation 演示错误创建
// Go 有多种创建错误的方式
func demonstrateErrorCreation() {
	fmt.Println("\n--- 错误创建 ---")

	// 方式1：errors.New（简单错误）
	err1 := errors.New("文件不存在")
	fmt.Printf("错误1: %v\n", err1)

	// 方式2：fmt.Errorf（格式化错误）
	username := "alice"
	err2 := fmt.Errorf("用户 %s 不存在", username)
	fmt.Printf("错误2: %v\n", err2)

	// 方式3：带上下文的错误
	err3 := fmt.Errorf("处理用户 %s 失败: %v", username, err1)
	fmt.Printf("错误3: %v\n", err3)

	// 实际应用：函数返回错误
	result, err := divide(10, 0)
	if err != nil {
		fmt.Printf("除法错误: %v\n", err)
	} else {
		fmt.Printf("结果: %.2f\n", result)
	}
}

// divide 除法运算（返回错误）
func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("除数不能为0")
	}
	return a / b, nil
}

// demonstrateCustomError 演示自定义错误类型
// 自定义错误类型可以提供更多信息
func demonstrateCustomError() {
	fmt.Println("\n--- 自定义错误 ---")

	// 定义自定义错误
	type ValidationError struct {
		Field   string
		Message string
	}

	func (e *ValidationError) Error() string {
		return fmt.Sprintf("验证失败 [%s]: %s", e.Field, e.Message)
	}

	// 使用自定义错误
	err := &ValidationError{
		Field:   "email",
		Message: "邮箱格式不正确",
	}
	fmt.Printf("自定义错误: %v\n", err)

	// 类型断言检查错误类型
	if validationErr, ok := err.(*ValidationError); ok {
		fmt.Printf("字段: %s, 消息: %s\n", validationErr.Field, validationErr.Message)
	}

	// 实际应用：不同错误类型
	userErr := validateUser("", "invalid-email")
	if userErr != nil {
		fmt.Printf("验证错误: %v\n", userErr)
	}
}

// ValidationError 验证错误
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("验证失败 [%s]: %s", e.Field, e.Message)
}

// validateUser 验证用户
func validateUser(name, email string) error {
	if name == "" {
		return &ValidationError{
			Field:   "name",
			Message: "姓名不能为空",
		}
	}
	if !isValidEmail(email) {
		return &ValidationError{
			Field:   "email",
			Message: "邮箱格式不正确",
		}
	}
	return nil
}

// isValidEmail 简单的邮箱验证
func isValidEmail(email string) bool {
	return len(email) > 0 && email != "invalid-email"
}
