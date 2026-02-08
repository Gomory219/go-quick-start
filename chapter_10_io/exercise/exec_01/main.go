package main

import (
	"fmt"
	"strings"
)

// TODO: 实现自定义 Reader
type UpperCaseReader struct {
	str string
}

func (ucr *UpperCaseReader) Read() string {
	return strings.ToUpper(ucr.str)
}

func main() {
	fmt.Println("=== 自定义 Reader 练习 ===")

	// TODO: 1. 定义 UpperCaseReader 结构体
	// TODO: 2. 实现 Read 方法
	// TODO: 3. 在 main 中测试
	var ucr = &UpperCaseReader{str: "Hello Go"}
	fmt.Printf("%s\n", ucr.Read())
}
