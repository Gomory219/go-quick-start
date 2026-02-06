package main

import (
	"errors"
	"fmt"
)

// 练习3：错误包装

// 题目描述：
// 实现一个简单的数据库查询函数。
// 要求：
// 1. 定义错误常量 ErrUserNotFound
// 2. 编写函数 getUser(userID int) (string, error)，如果 userID == 999，返回 ErrUserNotFound
// 3. 编写函数 processUser(userID int) error，调用 getUser，如果出错，包装错误并返回
// 4. 在 main 中使用 errors.Is 检查错误

// TODO: 定义错误常量
var ErrUserNotFound = errors.New("用户不存在")

// TODO: 实现 getUser 函数
func getUser(userID int) (string, error) {
	// 在这里实现
	if userID == 999 {
		return "", ErrUserNotFound
	}
	return "User", nil
}

// TODO: 实现 processUser 函数
// 提示：使用 fmt.Errorf("...: %w", err) 包装错误
func processUser(userID int) error {
	// 在这里实现
	_, error := getUser(userID)
	if error != nil {
		return fmt.Errorf("查找用户错误:%w", error)
	}
	return nil
}

func main() {
	fmt.Println("=== 练习3：错误包装 ===")

	err := processUser(999)
	if errors.Is(err, ErrUserNotFound) {
		fmt.Printf("✅ 使用 errors.Is 检查成功: %v\n", err)
	} else {
		fmt.Printf("❌ 错误检查失败\n")
	}
}
