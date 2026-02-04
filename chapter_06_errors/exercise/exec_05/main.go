package main

import (
	"errors"
	"fmt"
)

// 练习5：综合应用

// 题目描述：
// 实现一个简单的用户服务，包含完整的错误处理。
// 要求：
// 1. 定义错误常量：ErrUserNotFound, ErrInvalidInput
// 2. 定义 User 结构体（ID int, Name string）
// 3. 实现 validateUser(user User) error 函数
// 4. 实现 findUser(userID int) (*User, error) 函数
// 5. 实现 createUser(name string) (*User, error) 函数，包含验证和查找
// 6. 所有错误都要包含足够的上下文信息

// TODO: 定义错误常量
var (
	// 在这里定义错误常量
)

// TODO: 定义 User 结构体
type User struct {
	// 在这里定义字段
}

// TODO: 实现 validateUser 函数
func validateUser(user User) error {
	// 在这里实现
	return nil
}

// TODO: 实现 findUser 函数
func findUser(userID int) (*User, error) {
	// 在这里实现
	// 提示：模拟数据库查询，如果 userID == 999，返回 ErrUserNotFound
	return nil, nil
}

// TODO: 实现 createUser 函数
func createUser(name string) (*User, error) {
	// 在这里实现
	// 1. 创建 User
	// 2. 验证用户（validateUser）
	// 3. 检查用户是否已存在（findUser）
	// 4. 返回用户或错误
	return nil, nil
}

func main() {
	fmt.Println("=== 练习5：综合应用 ===")

	user, err := createUser("Alice")
	if err != nil {
		fmt.Printf("创建失败: %v\n", err)
	} else {
		fmt.Printf("创建成功: %+v\n", user)
	}

	user2, err := createUser("")
	if err != nil {
		fmt.Printf("创建失败: %v\n", err)
	} else {
		fmt.Printf("创建成功: %+v\n", user2)
	}
}
