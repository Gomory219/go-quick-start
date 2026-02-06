package main

import (
	"errors"
	"fmt"
	"strings"
)

// 练习1：基本错误处理

// 题目描述：
// 编写一个函数，验证用户输入。
// 要求：
// 1. 函数签名：func validateUser(name, email string) error
// 2. 如果 name 为空，返回错误"姓名不能为空"
// 3. 如果 email 为空，返回错误"邮箱不能为空"
// 4. 如果 email 不包含 "@"，返回错误"邮箱格式不正确"
// 5. 使用 errors.New 或 fmt.Errorf 创建错误

// TODO: 实现 validateUser 函数
func validateUser(name, email string) error {
	// 在这里实现
	if name == "" {
		return errors.New("姓名不能为空")
	} else if email == "" {
		return errors.New("邮箱不能为空")
	} else if !strings.Contains(email, "@") {
		return errors.New("邮箱格式不正确")
	}
	return nil
}

func main() {
	fmt.Println("=== 练习1：基本错误处理 ===")

	testCases := []struct {
		name     string
		email    string
		hasError bool
	}{
		{"Alice", "alice@example.com", false},
		{"", "alice@example.com", true},
		{"Bob", "", true},
		{"Charlie", "invalid-email", true},
	}

	for _, tc := range testCases {
		err := validateUser(tc.name, tc.email)
		if tc.hasError {
			if err != nil {
				fmt.Printf("✅ 正确捕获错误: %v\n", err)
			} else {
				fmt.Printf("❌ 应该返回错误但没有\n")
			}
		} else {
			if err != nil {
				fmt.Printf("❌ 不应该有错误: %v\n", err)
			} else {
				fmt.Printf("✅ 验证通过\n")
			}
		}
	}
}
