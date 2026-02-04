package main

import (
	"fmt"
	"strconv"
)

const (
	UserStatusInactive = iota
	UserStatusActive
	UserStatusSuspended
)

func createUser(name string, ageStr string, status int) (string, error) {
	age, err := strconv.Atoi(ageStr)
	if err != nil {
		return "", fmt.Errorf("年龄转换失败: %w", err)
	}

	if age < 0 || age > 150 {
		return "", fmt.Errorf("年龄无效: 必须在 0-150 之间")
	}

	statusStr := ""
	switch status {
	case UserStatusInactive:
		statusStr = "Inactive"
	case UserStatusActive:
		statusStr = "Active"
	case UserStatusSuspended:
		statusStr = "Suspended"
	default:
		statusStr = "Unknown"
	}

	return fmt.Sprintf("用户: %s, 年龄: %d, 状态: %s", name, age, statusStr), nil
}

func main() {
	fmt.Println("=== 用户信息管理 ===")

	// 用户1: 张三, 25岁, Active
	user1, err := createUser("张三", "25", UserStatusActive)
	if err != nil {
		fmt.Printf("用户: 张三, 年龄: 25, 状态: 错误: %v\n", err)
	} else {
		fmt.Println(user1)
	}

	// 用户2: 李四, 30岁, Active
	user2, err := createUser("李四", "30", UserStatusActive)
	if err != nil {
		fmt.Printf("用户: 李四, 年龄: 30, 状态: 错误: %v\n", err)
	} else {
		fmt.Println(user2)
	}

	// 用户3: 王五, 200岁, Active (年龄超出范围)
	user3, err := createUser("王五", "200", UserStatusActive)
	if err != nil {
		fmt.Printf("用户: 王五, 年龄: 200, 状态: 错误: %v\n", err)
	} else {
		fmt.Println(user3)
	}

	// 用户4: 赵六, 18岁, Suspended
	user4, err := createUser("赵六", "18", UserStatusSuspended)
	if err != nil {
		fmt.Printf("用户: 赵六, 年龄: 18, 状态: 错误: %v\n", err)
	} else {
		fmt.Println(user4)
	}
}
