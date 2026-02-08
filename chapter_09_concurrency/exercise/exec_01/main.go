package main

import (
	"fmt"
	"sync"
)

// TODO: 完成 goroutine 并发处理练习
func processNumber() {
	var wg sync.WaitGroup
	for i := range 10 {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			fmt.Printf("正在处理%v\n", i)
		}(i)
	}
	wg.Wait()
}

func main() {
	fmt.Println("=== Goroutine 并发处理练习 ===")

	// TODO: 1. 创建 processNumber 函数
	// TODO: 2. 使用 goroutine 并发处理 1-10
	// TODO: 3. 使用 WaitGroup 确保所有 goroutine 完成
	processNumber()
}
