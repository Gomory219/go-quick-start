package main

import (
	"fmt"
	"time"
)

// TODO: 完成 select 练习

func main() {
	fmt.Print("=== Select 多路复用练习 ===\n")

	// TODO: 1. 创建 fastCh 和 slowCh
	// TODO: 2. 启动 goroutine 分别发送消息
	// TODO: 3. 使用 select 监听两个 channel 和超时
	// TODO: 4. 输出结果

	fastCh := make(chan int, 10)
	slowCh := make(chan int, 10)

	go func() {
		for i := range 10 {
			fastCh <- i
			time.Sleep(100 * time.Millisecond)
		}
	}()

	go func() {
		for i := range 10 {
			slowCh <- i
			time.Sleep(200 * time.Millisecond)
		}
	}()

	for range 20 {
		select {
		case val := <-fastCh:
			fmt.Printf("处理来自快的%v\n", val)
		case val := <-slowCh:
			fmt.Printf("处理来自慢的%v\n", val)
		case <-time.After(150 * time.Millisecond):
			fmt.Printf("===========超时===========\n")
		}
	}
}
