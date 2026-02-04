package main

import (
	"fmt"
	"strconv"
)

func main() {
	num1Str, num2Str := "456", "123"
	calculate(num1Str, num2Str)
}

func calculate(num1 string, num2 string) {
	n1, err := strconv.Atoi(num1)
	if err != nil {
		fmt.Printf("转换失败：%v \n", err)
		return
	}
	n2, err := strconv.Atoi(num2)
	if err != nil {
		fmt.Printf("转换失败：%v \n", err)
		return
	}
	fmt.Printf("和: %v \n", n1+n2)
	fmt.Printf("差: %v \n", n1-n2)
	fmt.Printf("积: %v \n", n1*n2)
	fmt.Printf("商: %v \n", n1/n2)

}
