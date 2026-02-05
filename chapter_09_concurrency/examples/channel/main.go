package main

import (
    "fmt"
    "time"
)

// 演示 Channel 的基本使用
//
// Channel 是 goroutine 之间通信的主要方式
// Go 哲学："不要通过共享内存来通信，而要通过通信来共享内存"
// 与 Java BlockingQueue 类似，但更轻量级
func main() {
    fmt.Println("=== Channel 基础演示 ===\n")

    demonstrateBasicChannel()
    demonstrateBidirectionalChannel()
    demonstrateChannelClose()
    demonstrateRangeChannel()
    demonstrateChannelSelect()
    demonstrateFanOutFanIn()
}

// 演示基本 channel 创建和使用
func demonstrateBasicChannel() {
    fmt.Println("--- 基本 Channel ---")

    // 创建无缓冲 channel（同步 channel）
    ch := make(chan int)

    // 启动一个 goroutine 发送数据
    go func() {
        fmt.Println("发送方：准备发送数据...")
        ch <- 42 // 发送数据，会阻塞直到有接收者
        fmt.Println("发送方：数据已发送")
    }()

    // 主 goroutine 接收数据
    fmt.Println("接收方：等待数据...")
    value := <-ch // 接收数据，会阻塞直到有发送者
    fmt.Printf("接收方：收到数据 %d\n", value)

    fmt.Println()
}

// 演示双向 channel 通信
func demonstrateBidirectionalChannel() {
    fmt.Println("--- 双向 Channel 通信 ---")

    ch := make(chan string)

    // 发送方 goroutine
    go func() {
        messages := []string{"Hello", "Go", "Channel"}
        for _, msg := range messages {
            time.Sleep(100 * time.Millisecond)
            ch <- msg
            fmt.Printf("发送: %s\n", msg)
        }
        close(ch) // 发送完毕，关闭 channel
    }()

    // 接收方
    for msg := range ch {
        fmt.Printf("接收: %s\n", msg)
    }

    fmt.Println()
}

// 演示 channel 关闭和检测
func demonstrateChannelClose() {
    fmt.Println("--- Channel 关闭和检测 ---")

    ch := make(chan int, 3)

    // 发送数据
    go func() {
        for i := 1; i <= 3; i++ {
            ch <- i
            fmt.Printf("发送: %d\n", i)
        }
        close(ch)
        fmt.Println("Channel 已关闭")
    }()

    time.Sleep(100 * time.Millisecond)

    // 接收数据并检测 channel 是否关闭
    for {
        value, ok := <-ch
        if !ok {
            fmt.Printf("Channel 已关闭，最后一个值: %v\n", value)
            break
        }
        fmt.Printf("接收: %d\n", value)
    }

    fmt.Println()
}

// 演示使用 range 遍历 channel
func demonstrateRangeChannel() {
    fmt.Println("--- Range Channel ---")

    ch := make(chan string)

    // 发送方
    go func() {
        for i := 1; i <= 5; i++ {
            ch <- fmt.Sprintf("消息 %d", i)
        }
        close(ch) // 必须关闭，否则 range 会一直阻塞
    }()

    // 接收方：使用 range 自动遍历直到 channel 关闭
    for msg := range ch {
        fmt.Println("收到:", msg)
    }

    fmt.Println()
}

// 演示带缓冲 channel
// 有缓冲 channel 不会立即阻塞，直到缓冲满
func demonstrateBufferedChannel() {
    fmt.Println("--- 有缓冲 Channel ---")

    // 创建缓冲大小为 2 的 channel
    ch := make(chan string, 2)

    // 发送数据（不会阻塞，因为缓冲未满）
    ch <- "消息 1"
    ch <- "消息 2"
    fmt.Println("发送了 2 条消息到缓冲 channel")

    // 再次发送会阻塞（因为缓冲已满）
    // ch <- "消息 3"  // 如果取消注释，这里会阻塞

    // 接收数据
    fmt.Println("接收:", <-ch)
    fmt.Println("接收:", <-ch)

    fmt.Println()
}

// 演示 select 语句
// select 可以同时监听多个 channel
func demonstrateChannelSelect() {
    fmt.Println("--- Select 语句 ---")

    ch1 := make(chan string)
    ch2 := make(chan string)

    // 发送方 1
    go func() {
        time.Sleep(100 * time.Millisecond)
        ch1 <- "来自 Channel 1"
    }()

    // 发送方 2
    go func() {
        time.Sleep(200 * time.Millisecond)
        ch2 <- "来自 Channel 2"
    }()

    // 使用 select 接收
    for i := 0; i < 2; i++ {
        select {
        case msg := <-ch1:
            fmt.Println("从 ch1 接收:", msg)
        case msg := <-ch2:
            fmt.Println("从 ch2 接收:", msg)
        }
    }

    fmt.Println()
}

// 演示 Fan-out 和 Fan-in 模式
// 这是 Go 中常见的并发模式
func demonstrateFanOutFanIn() {
    fmt.Println("--- Fan-out / Fan-in 模式 ---")

    // Fan-out: 分发任务到多个 worker
    // Fan-in: 聚合多个 worker 的结果

    jobs := make(chan int, 5)
    results := make(chan int, 5)

    // 启动 3 个 worker goroutine
    for w := 1; w <= 3; w++ {
        go worker(w, jobs, results)
    }

    // 发送 5 个任务
    for j := 1; j <= 5; j++ {
        fmt.Printf("发送任务 %d\n", j)
        jobs <- j
    }
    close(jobs)

    // 收集结果
    for r := 1; r <= 5; r++ {
        result := <-results
        fmt.Printf("收到结果: %d\n", result)
    }

    fmt.Println()
}

// worker 处理任务的函数
func worker(id int, jobs <-chan int, results chan<- int) {
    for j := range jobs {
        fmt.Printf("Worker %d 开始处理任务 %d\n", id, j)
        time.Sleep(100 * time.Millisecond) // 模拟工作
        results <- j * 2                   // 返回结果
        fmt.Printf("Worker %d 完成任务 %d\n", id, j)
    }
}
