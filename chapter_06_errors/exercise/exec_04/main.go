package main

import (
	"errors"
	"fmt"
)

// 练习4：错误传播

// 题目描述：
// 实现一个多层调用的错误传播示例。
// 要求：
// 1. 底层函数：parseNumber(str string) (int, error)
// 2. 中层函数：processNumber(str string) (int, error)，调用 parseNumber
// 3. 顶层函数：handleRequest(str string) error，调用 processNumber
// 4. 每层都要包装错误，添加上下文信息
// 5. 在 main 中打印完整的错误链

// TODO: 实现 parseNumber 函数
func parseNumber(str string) (int, error) {
	// 在这里实现
	// 提示：使用 strconv.Atoi，如果失败返回错误
	return 0, nil
}

// TODO: 实现 processNumber 函数
// 提示：调用 parseNumber，如果出错，使用 fmt.Errorf("处理数字失败: %w", err)
func processNumber(str string) (int, error) {
	// 在这里实现
	return 0, nil
}

// TODO: 实现 handleRequest 函数
// 提示：调用 processNumber，如果出错，使用 fmt.Errorf("处理请求失败: %w", err)
func handleRequest(str string) error {
	// 在这里实现
	return nil
}

func main() {
	fmt.Println("=== 练习4：错误传播 ===")

	err := handleRequest("abc")
	if err != nil {
		fmt.Printf("错误链: %v\n", err)
		fmt.Println("✅ 错误传播成功")
	}
}
