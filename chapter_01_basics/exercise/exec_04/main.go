package main

import (
	"fmt"
	"quick-start-cursor/chapter_01_basics/exercise/exec_04/calculator"
)

func main() {
	fmt.Println("=== 计算器演示 ===")
	fmt.Printf("10 + 5 = %d\n", calculator.Add(10, 5))
	fmt.Printf("10 - 5 = %d\n", calculator.Subtract(10, 5))
	fmt.Printf("10 * 5 = %d\n", calculator.Multiply(10, 5))

	result, err := calculator.Divide(10, 5)
	if err != nil {
		fmt.Printf("10 / 5 = 错误: %v\n", err)
	} else {
		fmt.Printf("10 / 5 = %d\n", result)
	}

	result, err = calculator.Divide(10, 0)
	if err != nil {
		fmt.Printf("10 / 0 = 错误: %v\n", err)
	} else {
		fmt.Printf("10 / 0 = %d\n", result)
	}
}
