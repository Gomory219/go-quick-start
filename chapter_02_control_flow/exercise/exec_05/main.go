package main

import (
	"fmt"
)

// 练习5：综合应用

// 题目描述：
// 编写一个简单的用户权限检查系统。
// 要求：
// 1. 定义用户角色常量（使用 iota）：Guest, User, Admin
// 2. 编写函数 checkPermission(role int, resource string) bool
//    - Guest: 只能访问 "public"
//    - User: 可以访问 "public", "user"
//    - Admin: 可以访问所有资源
// 3. 使用 switch 语句实现权限检查
// 4. 在 main 中测试各种组合

// TODO: 定义角色常量（使用 iota）
const (
	Guest = iota
	User
	Admin
	// 在这里定义 Guest, User, Admin
)

// TODO: 实现 checkPermission 函数
func checkPermission(role int, resource string) bool {
	// 在这里实现你的代码
	// 提示：
	// - 使用 switch role
	// - 在每个 case 中检查 resource
	// - Guest 只能访问 "public"
	// - User 可以访问 "public", "user"
	// - Admin 可以访问所有（返回 true）
	switch role {
	case Guest:
		return resource == "public"
	case User:
		return resource == "public" || resource == "user"
	case Admin:
		return true
	default:
		return false
	}
}

func main() {
	fmt.Println("=== 练习5：综合应用 ===")

	// 测试用例
	testCases := []struct {
		role     int
		resource string
		expected bool
	}{
		{Guest, "public", true},
		{Guest, "user", false},
		{Guest, "admin", false},
		{User, "public", true},
		{User, "user", true},
		{User, "admin", false},
		{Admin, "public", true},
		{Admin, "user", true},
		{Admin, "admin", true},
	}

	for _, tc := range testCases {
		result := checkPermission(tc.role, tc.resource)
		status := "✅"
		if result != tc.expected {
			status = "❌"
		}

		roleName := "Unknown"
		switch tc.role {
		case Guest:
			roleName = "Guest"
		case User:
			roleName = "User"
		case Admin:
			roleName = "Admin"
		}

		fmt.Printf("%s 角色=%s, 资源=%s -> %v (期望: %v)\n",
			status, roleName, tc.resource, result, tc.expected)
	}
}
