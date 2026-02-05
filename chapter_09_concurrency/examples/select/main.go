package main

import (
    "fmt"
    "time"
)

// 演示 Select 语句的使用
//
// Select 是 Go 中处理多个 channel 的多路复用机制
// 类似于 Java 的 NIO Selector
//
// Select 的特点：
// 1. 同时监听多个 channel 操作
// 2. 随机选择一个已准备的 case
// 3. 如果没有 case 准备好，执行 default（如果有）
// 4. 如果没有 default 且没有 case 准备好，会阻塞
func main() {
    fmt.Println("=== Select 语句演示 ===\n")

    demonstrateBasicSelect()
    demonstrateSelectWithDefault()
    demonstrateSelectTimeout()
    demonstrateSelectQuit()
    demonstrateSelectNonBlocking()
    demonstrateRandomSelection()
}

// 演示基本的 select 用法
func demonstrateBasicSelect() {
    fmt.Println("--- 基本 Select ---")

    ch1 := make(chan string)
    ch2 := make(chan string)

    // 启动两个发送方
    go func() {
        time.Sleep(200 * time.Millisecond)
        ch1 <- "来自 Channel 1"
    }()

    go func() {
        time.Sleep(100 * time.Millisecond)
        ch2 <- "来自 Channel 2"
    }()

    // select 等待多个 channel 中任意一个准备就绪
    select {
    case msg := <-ch1:
        fmt.Println("从 ch1 接收:", msg)
    case msg := <-ch2:
        fmt.Println("从 ch2 接收:", msg)
    }

    fmt.Println()
}

// 演示带 default 的 select
// default 使得 select 变成非阻塞
func demonstrateSelectWithDefault() {
    fmt.Println("--- 带 Default 的 Select ---")

    ch := make(chan string)

    select {
    case msg := <-ch:
        fmt.Println("收到消息:", msg)
    default:
        fmt.Println("没有消息，执行 default")
    }

    fmt.Println()
}

// 演示使用 select 实现超时
// 这是一个非常实用的模式
func demonstrateSelectTimeout() {
    fmt.Println("--- Select 超时控制 ---")

    // 模拟一个慢操作
    ch := make(chan string)

    go func() {
        time.Sleep(2 * time.Second) // 模拟耗时操作
        ch <- "操作完成"
    }()

    select {
    case result := <-ch:
        fmt.Println("收到结果:", result)
    case <-time.After(1 * time.Second):
        fmt.Println("超时！操作未在 1 秒内完成")
    }

    fmt.Println()

    // 另一个例子：操作在超时前完成
    ch2 := make(chan string)

    go func() {
        time.Sleep(500 * time.Millisecond) // 快速完成
        ch2 <- "快速操作完成"
    }()

    select {
    case result := <-ch2:
        fmt.Println("收到结果:", result)
    case <-time.After(1 * time.Second):
        fmt.Println("超时！")
    }

    fmt.Println()
}

// 演示使用 select 实现退出信号
// 这是控制 goroutine 生命周期的常见模式
func demonstrateSelectQuit() {
    fmt.Println("--- Select 退出信号 ---")

    done := make(chan struct{})
    results := make(chan int)

    // 启动一个工作 goroutine
    go workerWithQuit(done, results)

    // 收集几个结果
    for i := 0; i < 3; i++ {
        result := <-results
        fmt.Printf("收到结果: %d\n", result)
    }

    // 发送退出信号
    fmt.Println("发送退出信号...")
    close(done)

    // 等待 worker 退出
    time.Sleep(100 * time.Millisecond)
    fmt.Println()
}

// workerWithQuit 带退出信号的工作函数
func workerWithQuit(done <-chan struct{}, results chan<- int) {
    i := 0
    for {
        select {
        case <-done:
            fmt.Println("收到退出信号，worker 退出")
            return
        default:
            // 正常工作
            i++
            results <- i
            time.Sleep(100 * time.Millisecond)
        }
    }
}

// 演示非阻塞发送和接收
// 使用 default 实现非阻塞的 channel 操作
func demonstrateSelectNonBlocking() {
    fmt.Println("--- 非阻塞 Send 和 Receive ---")

    ch := make(chan int)
    ch2 := make(chan int, 1)

    // 非阻塞接收
    select {
    case v := <-ch:
        fmt.Println("接收:", v)
    default:
        fmt.Println("ch 没有数据可接收")
    }

    // 非阻塞发送
    select {
    case ch <- 1:
        fmt.Println("发送成功")
    default:
        fmt.Println("ch 无法发送（没有接收者或缓冲已满）")
    }

    // 有缓冲 channel 的非阻塞发送
    select {
    case ch2 <- 1:
        fmt.Println("ch2 发送成功（有缓冲）")
    default:
        fmt.Println("ch2 无法发送")
    }

    fmt.Println()
}

// 演示 select 的随机选择特性
// 当多个 case 同时准备就绪时，select 会随机选择一个
func demonstrateRandomSelection() {
    fmt.Println("--- Select 随机选择 ---")

    ch1 := make(chan string, 1)
    ch2 := make(chan string, 1)
    ch3 := make(chan string, 1)

    // 三个 channel 都有数据
    ch1 <- "A"
    ch2 <- "B"
    ch3 <- "C"

    // 多次执行，观察 select 的随机选择
    fmt.Println("多次执行 select，观察随机选择：")
    for i := 0; i < 5; i++ {
        select {
        case <-ch1:
            fmt.Println("选择: A")
        case <-ch2:
            fmt.Println("选择: B")
        case <-ch3:
            fmt.Println("选择: C")
        }
    }

    fmt.Println()
}

// 演示同时处理发送和接收
func demonstrateSendAndReceive() {
    fmt.Println("--- 同时处理 Send 和 Receive ---")

    ch := make(chan string)
    done := make(chan bool)

    go func() {
        for i := 1; i <= 3; i++ {
            ch <- fmt.Sprintf("消息 %d", i)
            time.Sleep(100 * time.Millisecond)
        }
        done <- true
    }()

    for {
        select {
        case msg := <-ch:
            fmt.Println("收到:", msg)
        case <-done:
            fmt.Println("发送方完成")
            fmt.Println()
            return
        }
    }
}
