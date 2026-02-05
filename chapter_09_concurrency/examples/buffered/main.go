package main

import (
    "fmt"
    "time"
)

// 演示有缓冲 Channel 的使用
//
// 有缓冲 Channel vs 无缓冲 Channel：
// - 无缓冲：发送和接收是同步的（类似握手）
// - 有缓冲：发送和接收是异步的（有容量限制）
//
// 与 Java 对比：
// - 无缓冲 Channel ≈ SynchronousQueue
// - 有缓冲 Channel ≈ ArrayBlockingQueue
func main() {
    fmt.Println("=== 有缓冲 Channel 演示 ===\n")

    demonstrateBufferedBasics()
    demonstrateBufferedCapacity()
    demonstrateBufferedLen()
    demonstrateProducerConsumer()
    demonstrateBufferedVsUnbuffered()
}

// 演示基本的有缓冲 channel
func demonstrateBufferedBasics() {
    fmt.Println("--- 基本 Buffered Channel ---")

    // 创建缓冲大小为 3 的 channel
    ch := make(chan string, 3)

    fmt.Println("缓冲大小:", cap(ch))

    // 发送数据（不会阻塞，因为缓冲未满）
    ch <- "消息 1"
    fmt.Printf("发送后缓冲长度: %d\n", len(ch))

    ch <- "消息 2"
    fmt.Printf("发送后缓冲长度: %d\n", len(ch))

    ch <- "消息 3"
    fmt.Printf("发送后缓冲长度: %d\n", len(ch))

    // 再次发送会阻塞（缓冲已满）
    // ch <- "消息 4"  // 会阻塞

    fmt.Println("缓冲已满")

    // 接收数据
    fmt.Printf("接收: %s\n", <-ch)
    fmt.Printf("接收后缓冲长度: %d\n", len(ch))

    fmt.Printf("接收: %s\n", <-ch)
    fmt.Printf("接收后缓冲长度: %d\n", len(ch))

    fmt.Println()
}

// 演示缓冲容量的使用
func demonstrateBufferedCapacity() {
    fmt.Println("--- 缓冲容量演示 ---")

    // 创建不同缓冲大小的 channel
    ch1 := make(chan int, 1) // 缓冲大小为 1
    ch2 := make(chan int, 5) // 缓冲大小为 5

    fmt.Printf("ch1 缓冲大小: %d\n", cap(ch1))
    fmt.Printf("ch2 缓冲大小: %d\n", cap(ch2))

    // ch1 只能容纳 1 个元素
    ch1 <- 1
    fmt.Println("ch1 发送 1 个元素")
    // ch1 <- 2  // 缓冲满，会阻塞

    // ch2 可以容纳 5 个元素
    for i := 1; i <= 5; i++ {
        ch2 <- i
    }
    fmt.Println("ch2 发送 5 个元素")
    // ch2 <- 6  // 缓冲满，会阻塞

    fmt.Println()
}

// 演示 len 和 cap 函数
func demonstrateBufferedLen() {
    fmt.Println("--- len 和 cap 函数 ---")

    ch := make(chan int, 5)

    fmt.Printf("初始状态 - cap: %d, len: %d\n", cap(ch), len(ch))

    for i := 1; i <= 3; i++ {
        ch <- i
        fmt.Printf("发送 %d - cap: %d, len: %d\n", i, cap(ch), len(ch))
    }

    for i := 1; i <= 2; i++ {
        <-ch
        fmt.Printf("接收后 - cap: %d, len: %d\n", cap(ch), len(ch))
    }

    fmt.Println()
}

// 演示生产者-消费者模式
// 有缓冲 channel 常用于解耦生产者和消费者
func demonstrateProducerConsumer() {
    fmt.Println("--- 生产者-消费者模式 ---")

    // 缓冲大小为 10 的 channel
    ch := make(chan int, 10)

    // 启动生产者
    go producer(ch)

    // 启动消费者
    go consumer(ch)

    // 等待一段时间
    time.Sleep(500 * time.Millisecond)
    fmt.Println()
}

// producer 生产数据
func producer(ch chan<- int) {
    for i := 1; i <= 5; i++ {
        fmt.Printf("生产者：生产 %d\n", i)
        ch <- i
        time.Sleep(50 * time.Millisecond)
    }
    close(ch)
    fmt.Println("生产者：生产完毕")
}

// consumer 消费数据
func consumer(ch <-chan int) {
    for value := range ch {
        fmt.Printf("消费者：消费 %d\n", value)
        time.Sleep(80 * time.Millisecond) // 消费比生产慢
    }
    fmt.Println("消费者：消费完毕")
}

// 演示有缓冲 vs 无缓冲 channel 的区别
func demonstrateBufferedVsUnbuffered() {
    fmt.Println("--- 有缓冲 vs 无缓冲 Channel ---")

    // 无缓冲 channel
    unbuffered := make(chan int)

    // 有缓冲 channel
    buffered := make(chan int, 2)

    fmt.Println("测试无缓冲 channel（同步）:")
    fmt.Println("发送方发送，必须等待接收方接收")

    go func() {
        unbuffered <- 1
        fmt.Println("无缓冲发送：发送完成")
    }()

    time.Sleep(50 * time.Millisecond) // 让 goroutine 先运行

    <-unbuffered
    fmt.Println("无缓冲接收：接收完成")

    fmt.Println()

    fmt.Println("测试有缓冲 channel（异步）:")
    fmt.Println("发送方发送，不需要等待接收方接收（缓冲未满时）")

    buffered <- 1
    fmt.Println("有缓冲发送：发送完成（立即返回）")

    time.Sleep(100 * time.Millisecond)

    <-buffered
    fmt.Println("有缓冲接收：接收完成")

    fmt.Println()
}

// 演示带缓冲的速率限制
// 这是一个常见模式：使用有缓冲 channel 控制处理速率
func demonstrateRateLimiting() {
    fmt.Println("--- 速率限制模式 ---")

    // 缓冲大小为 3，最多允许 3 个并发请求
    limiter := make(chan struct{}, 3)

    for i := 1; i <= 5; i++ {
        go func(id int) {
            limiter <- struct{}{} // 获取许可（如果缓冲满则阻塞）

            fmt.Printf("请求 %d 开始处理\n", id)
            time.Sleep(100 * time.Millisecond)
            fmt.Printf("请求 %d 处理完成\n", id)

            <-limiter // 释放许可
        }(i)
    }

    time.Sleep(500 * time.Millisecond)
    fmt.Println()
}
