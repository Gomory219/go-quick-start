package main

import (
	"errors"
	"fmt"
	"math/rand"
)

// 练习5：综合应用 这里有些搞不懂AI要我干嘛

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
	ErrUserNotFound = errors.New("用户不存在")
	ErrInvalidInput = errors.New("非法输入")
)

// TODO: 定义 User 结构体
type User struct {
	// 在这里定义字段
	ID   int
	Name string
}

// TODO: 实现 validateUser 函数
func validateUser(user User) error {
	// 在这里实现
	if user.Name == "" {
		return ErrInvalidInput
	}
	return nil
}

// TODO: 实现 findUser 函数
func findUser(userID int) (*User, error) {
	// 在这里实现
	// 提示：模拟数据库查询，如果 userID == 999，返回 ErrUserNotFound
	if userID == 999 {
		return nil, ErrUserNotFound
	}
	return nil, nil
}

// TODO: 实现 createUser 函数
func createUser(name string) (*User, error) {
	// 在这里实现
	// 1. 创建 User
	// 2. 验证用户（validateUser）
	// 3. 检查用户是否已存在（findUser）
	// 4. 返回用户或错误
	user := &User{
		ID:   rand.Int(),
		Name: name,
	}
	err := validateUser(*user)
	if err != nil {
		return nil, fmt.Errorf("验证用户时异常,%w", err)
	}
	_, err = findUser(user.ID)
	if err != nil {
		return nil, fmt.Errorf("保存失败,%w", err)
	}
	return user, nil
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
