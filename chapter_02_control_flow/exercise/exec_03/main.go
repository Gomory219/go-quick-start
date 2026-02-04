package main

import "fmt"

// 练习3：switch 语句

// 题目描述：
// 编写一个函数，根据 HTTP 状态码返回对应的状态消息。
// 要求：
// 1. 使用 switch 语句
// 2. 支持多值匹配（用逗号分隔）
// 3. 状态码分组：
//    - 200, 201, 204 -> "成功"
//    - 400, 401, 403, 404 -> "客户端错误"
//    - 500, 502, 503 -> "服务器错误"
//    - 其他 -> "未知状态码"

// TODO: 实现 getHTTPStatusMessage 函数
func getHTTPStatusMessage(code int) string {
	// 在这里实现你的代码
	// 提示：
	// - 使用 switch code
	// - 使用多值匹配：case 200, 201, 204:
	// - 使用 default 处理其他情况
	switch code {
	case 200, 201, 204:
		return "成功"
	case 400, 401, 403, 404:
		return "客户端错误"
	case 500, 502, 503:
		return "服务器错误"
	default:
		return "未知状态码"
	}
}

func main() {
	fmt.Println("=== 练习3：switch 语句 ===")

	// 测试用例
	testCases := []struct {
		code     int
		expected string
	}{
		{200, "成功"},
		{201, "成功"},
		{204, "成功"},
		{400, "客户端错误"},
		{401, "客户端错误"},
		{404, "客户端错误"},
		{500, "服务器错误"},
		{502, "服务器错误"},
		{999, "未知状态码"},
	}

	for _, tc := range testCases {
		result := getHTTPStatusMessage(tc.code)
		status := "✅"
		if result != tc.expected {
			status = "❌"
		}
		fmt.Printf("%s 状态码 %d -> %s (期望: %s)\n",
			status, tc.code, result, tc.expected)
	}
}
