package main

import (
	"fmt"
	"time"
)

// TODO: 完成 channel 通信练习

func producer(ch chan<- int) {
	for i := range 10 {
		ch <- i
		time.Sleep(50 * time.Millisecond)
	}
	close(ch)
}
func consumer(ch <-chan int, end chan int) {
	for e := range ch {
		fmt.Printf("处理%v\n", e)
		time.Sleep(100 * time.Millisecond)
	}
	end <- 0
}

func main() {
	fmt.Print("=== Channel 通信练习 ===\n")

	// TODO: 1. 创建 producer 函数
	// TODO: 2. 创建 consumer 函数
	// TODO: 3. 创建 channel 并启动 producer 和 consumer
	// TODO: 4. 等待完成

	ch := make(chan int, 10)
	end := make(chan int)
	go producer(ch)
	go consumer(ch, end)
	<-end
	fmt.Println("任务完成")
}
