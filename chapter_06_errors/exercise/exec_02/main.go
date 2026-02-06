package main

import "fmt"

// 练习2：自定义错误类型

// 题目描述：
// 定义一个自定义错误类型 ValidationError。
// 要求：
// 1. ValidationError 包含 Field（字段名）和 Message（错误消息）
// 2. 实现 Error() string 方法
// 3. 编写函数 validateAge(age int) error，如果 age < 0 或 age > 150，返回 ValidationError
// 4. 在 main 中使用类型断言提取错误信息

// TODO: 定义 ValidationError 结构体
type ValidationError struct {
	// 在这里定义字段
	Field   string
	Message string
}

// TODO: 实现 Error() 方法
func (e *ValidationError) Error() string {
	// 在这里实现
	return fmt.Sprintf("校验错误，字段[%v]:%v", e.Field, e.Message)
}

// TODO: 实现 validateAge 函数
func validateAge(age int) error {
	// 在这里实现
	if age < 0 || age > 150 {
		return &ValidationError{
			Field:   "age",
			Message: "年龄校验错误",
		}
	}
	return nil
}

func main() {
	fmt.Println("=== 练习2：自定义错误类型 ===")

	testCases := []int{25, -5, 200, 0}

	for _, age := range testCases {
		err := validateAge(age)
		if err != nil {
			// TODO: 使用类型断言提取 ValidationError
			// 提示：使用 err.(*ValidationError)
			fmt.Printf("年龄 %d: %v\n", age, err)
		} else {
			fmt.Printf("年龄 %d: 验证通过\n", age)
		}
	}
}
