package main

import (
	"errors"
	"fmt"
)

func main() {
	fmt.Println("=== 错误包装示例 ===")

	demonstrateErrorWrapping()
	demonstrateErrorsIs()
	demonstrateErrorsAs()
}

// demonstrateErrorWrapping 演示错误包装
// Go 1.13+ 支持错误包装，类似 Java 的异常链
func demonstrateErrorWrapping() {
	fmt.Println("\n--- 错误包装 ---")

	// 包装错误（使用 %w）
	originalErr := ErrNotFound
	wrappedErr := fmt.Errorf("查询失败: %w", originalErr)
	fmt.Printf("包装错误: %v\n", wrappedErr)

	// 多层包装
	err := processRequest(999)
	fmt.Printf("多层包装: %v\n", err)

	// 对比 Java：
	// Java 使用异常链：
	// throw new ServiceException("查询失败", originalException);
}

// processRequest 处理请求（演示多层错误包装）
func processRequest(userID int) error {
	err := getUser(userID)
	if err != nil {
		return fmt.Errorf("处理请求失败: %w", err)
	}
	return nil
}

// getUser 获取用户
func getUser(userID int) error {
	if userID == 999 {
		return fmt.Errorf("查询用户: %w", ErrNotFound)
	}
	return nil
}

// 错误常量
var ErrNotFound = errors.New("资源不存在")

// demonstrateErrorsIs 演示 errors.Is
// errors.Is 检查错误链中是否包含指定错误
func demonstrateErrorsIs() {
	fmt.Println("\n--- errors.Is ---")

	err := processRequest(999)

	// 方式1：直接比较（不适用于包装错误）
	if err == ErrNotFound {
		fmt.Println("直接比较：不匹配（因为错误被包装了）")
	}

	// 方式2：使用 errors.Is（推荐）
	if errors.Is(err, ErrNotFound) {
		fmt.Println("errors.Is：匹配（可以检查错误链）")
	}
}

// demonstrateErrorsAs 演示 errors.As
// errors.As 检查错误链中是否包含指定类型的错误
func demonstrateErrorsAs() {
	fmt.Println("\n--- errors.As ---")

	// 定义自定义错误类型
	type NotFoundError struct {
		Resource string
		ID       int
	}

	func (e *NotFoundError) Error() string {
		return fmt.Sprintf("%s (ID: %d) 不存在", e.Resource, e.ID)
	}

	// 创建并包装错误
	originalErr := &NotFoundError{Resource: "User", ID: 999}
	wrappedErr := fmt.Errorf("处理失败: %w", originalErr)

	// 使用 errors.As 提取错误
	var notFoundErr *NotFoundError
	if errors.As(wrappedErr, &notFoundErr) {
		fmt.Printf("提取错误: Resource=%s, ID=%d\n",
			notFoundErr.Resource, notFoundErr.ID)
	}
}
