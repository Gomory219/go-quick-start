package main

import (
	"fmt"
	"quick-start-cursor/chapter_08_packages/exercise/exec_01/mathutil"
	// TODO: 导入 mathutil 包
)

func main() {
	fmt.Print("=== 简单计算器 ===\n\n")

	// TODO: 调用 mathutil 包的函数进行计算
	// 1. 5 + 3 = ?
	// 2. 5 - 3 = ?
	// 3. 5 * 3 = ?
	// 4. 10 / 2 = ?
	// 5. 10 / 0 = ?
	res, err := mathutil.Calculate(5, 3, "+")
	if err == nil {
		fmt.Printf("5 + 3 = %v\n", res)
	} else {
		fmt.Println(err)
	}

	res, err = mathutil.Calculate(5, 3, "-")
	if err == nil {
		fmt.Printf("5 - 3 = %v\n", res)
	} else {
		fmt.Println(err)
	}

	res, err = mathutil.Calculate(5, 3, "*")
	if err == nil {
		fmt.Printf("5 * 3 = %v\n", res)
	} else {
		fmt.Println(err)
	}

	res, err = mathutil.Calculate(10, 2, "/")
	if err == nil {
		fmt.Printf("10 / 2 = %v\n", res)
	} else {
		fmt.Println(err)
	}

	res, err = mathutil.Calculate(10, 0, "/")
	if err == nil {
		fmt.Printf("10 / 0 = %v\n", res)
	} else {
		fmt.Println(err)
	}
}
