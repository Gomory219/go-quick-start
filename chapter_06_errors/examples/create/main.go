package main

import (
	"errors"
	"fmt"
)

func main() {
	fmt.Println("=== 错误创建示例 ===")

	demonstrateErrorsNew()
	demonstrateFmtErrorf()
	demonstrateErrorConstants()
}

// demonstrateErrorsNew 演示 errors.New
// errors.New 用于创建简单的错误消息
func demonstrateErrorsNew() {
	fmt.Println("\n--- errors.New ---")

	// 创建错误
	err := errors.New("操作失败")
	fmt.Printf("错误: %v\n", err)

	// 定义错误常量（推荐）
	var ErrNotFound = errors.New("资源不存在")
	var ErrPermissionDenied = errors.New("权限不足")

	fmt.Printf("错误常量1: %v\n", ErrNotFound)
	fmt.Printf("错误常量2: %v\n", ErrPermissionDenied)

	// 对比 Java：
	// Java 使用异常类：
	// throw new NotFoundException("资源不存在");
}

// 错误常量（推荐做法）
var (
	ErrNotFound          = errors.New("资源不存在")
	ErrPermissionDenied  = errors.New("权限不足")
	ErrInvalidInput      = errors.New("输入无效")
)

// demonstrateFmtErrorf 演示 fmt.Errorf
// fmt.Errorf 用于创建格式化的错误消息
func demonstrateFmtErrorf() {
	fmt.Println("\n--- fmt.Errorf ---")

	// 格式化错误
	userID := 123
	err := fmt.Errorf("用户 %d 不存在", userID)
	fmt.Printf("格式化错误: %v\n", err)

	// 带上下文的错误
	originalErr := ErrNotFound
	wrappedErr := fmt.Errorf("查询失败: %v", originalErr)
	fmt.Printf("包装错误: %v\n", wrappedErr)

	// 实际应用：错误链
	err = processUser(999)
	if err != nil {
		fmt.Printf("处理错误: %v\n", err)
	}
}

// processUser 处理用户（演示错误传播）
func processUser(userID int) error {
	// 模拟查询失败
	if userID == 999 {
		return fmt.Errorf("处理用户 %d: %w", userID, ErrNotFound)
	}
	return nil
}

// demonstrateErrorConstants 演示错误常量
// 使用错误常量可以方便地比较错误
func demonstrateErrorConstants() {
	fmt.Println("\n--- 错误常量 ---")

	// 返回错误常量
	err := getUser(999)
	if err == ErrNotFound {
		fmt.Println("错误匹配：资源不存在")
	}

	// 使用 errors.Is 检查（Go 1.13+）
	err = processUser(999)
	if errors.Is(err, ErrNotFound) {
		fmt.Println("使用 errors.Is 检查：资源不存在")
	}
}

// getUser 获取用户
func getUser(userID int) error {
	if userID == 999 {
		return ErrNotFound
	}
	return nil
}
