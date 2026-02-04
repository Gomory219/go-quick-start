package main

import "fmt"

func main() {
	var name string = "Go"
	age := 25
	var isActivate = true
	var (
		x = 1
		y = 2.5
		z = "Hello Go"
	)
	fmt.Printf("变量 name: 类型=string, 值=%s\n", name)
	fmt.Printf("变量 age: 类型=int, 值=%d\n", age)
	fmt.Printf("变量 isActivate: 类型=bool, 值=%t\n", isActivate)
	fmt.Printf("变量 x: 类型=int, 值=%d\n", x)
	fmt.Printf("变量 y: 类型=float64, 值=%.1f\n", y)
	fmt.Printf("变量 z: 类型=string, 值=%s\n", z)

}
