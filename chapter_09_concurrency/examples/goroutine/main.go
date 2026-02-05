package main

import (
    "fmt"
    "runtime"
    "sync"
    "time"
)

// 演示 Goroutine 的使用
//
// Goroutine 是 Go 的轻量级线程，由 Go 运行时管理
// 与 Java Thread 相比：
// - 栈大小：Java Thread ~1MB, Goroutine 初始 ~2KB（动态增长）
// - 创建成本：Java Thread 高（系统调用）, Goroutine 极低
// - 切换成本：Java Thread 高（内核态）, Goroutine 低（用户态）
// - 数量限制：Java Thread 几千个, Goroutine 百万个
func main() {
    fmt.Println("=== Goroutine 演示 ===\n")

    demonstrateBasicGoroutine()
    demonstrateGoroutineWithArgs()
    demonstrateAnonymousGoroutine()
    demonstrateManyGoroutines()
    demonstrateGoroutineWait()
    demonstrateGoroutineLeak()
}

// 演示基本的 goroutine 创建
func demonstrateBasicGoroutine() {
    fmt.Println("--- 基本 Goroutine ---")

    // 定义一个普通函数
    sayHello := func() {
        fmt.Println("Hello from goroutine!")
    }

    // 启动 goroutine：在函数调用前加 go 关键字
    go sayHello()

    // 主 goroutine 继续执行
    fmt.Println("Hello from main goroutine!")

    // 等待子 goroutine 完成（实际开发中应使用 WaitGroup 或 channel）
    time.Sleep(100 * time.Millisecond)

    fmt.Println()
}

// 演示带参数的 goroutine
func demonstrateGoroutineWithArgs() {
    fmt.Println("--- 带参数的 Goroutine ---")

    // 定义一个接收参数的函数
    printCount := func(name string, count int) {
        for i := 0; i < count; i++ {
            fmt.Printf("%s: %d\n", name, i)
        }
    }

    // 启动多个 goroutine，传入不同的参数
    go printCount("Goroutine A", 3)
    go printCount("Goroutine B", 3)

    // 主 goroutine
    printCount("Main", 3)

    // 等待所有 goroutine 完成
    time.Sleep(100 * time.Millisecond)

    fmt.Println()
}

// 演示匿名函数 goroutine
func demonstrateAnonymousGoroutine() {
    fmt.Println("--- 匿名函数 Goroutine ---")

    // 直接在 go 语句中使用匿名函数
    go func() {
        fmt.Println("Anonymous goroutine 1")
    }()

    // 带参数的匿名函数
    go func(msg string) {
        fmt.Println("Anonymous goroutine says:", msg)
    }("Hello Go!")

    time.Sleep(100 * time.Millisecond)

    fmt.Println()
}

// 演示大量 goroutine 的创建
// 这展示了 goroutine 的轻量级特性
func demonstrateManyGoroutines() {
    fmt.Println("--- 大量 Goroutine ---")

    // 创建 1000 个 goroutine
    // 在 Java 中创建 1000 个线程会有显著开销
    // 在 Go 中这几乎没有成本
    const numGoroutines = 1000

    var wg sync.WaitGroup
    wg.Add(numGoroutines)

    for i := 0; i < numGoroutines; i++ {
        go func(id int) {
            defer wg.Done()
            // 每个 goroutine 执行简单操作
            _ = id * 2
        }(i)
    }

    wg.Wait()
    fmt.Printf("成功创建并运行了 %d 个 goroutine\n", numGoroutines)

    // 显示当前 goroutine 数量
    fmt.Printf("当前 goroutine 数量: %d\n", runtime.NumGoroutine())

    fmt.Println()
}

// 演示使用 WaitGroup 等待 goroutine
// WaitGroup 类似于 Java 的 CountDownLatch
func demonstrateGoroutineWait() {
    fmt.Println("--- 使用 WaitGroup 等待 Goroutine ---")

    var wg sync.WaitGroup

    // 模拟执行任务
    tasks := []string{"Task 1", "Task 2", "Task 3", "Task 4", "Task 5"}

    for _, task := range tasks {
        wg.Add(1) // 增加等待计数

        go func(name string) {
            defer wg.Done() // 完成时减少计数

            // 模拟工作
            time.Sleep(50 * time.Millisecond)
            fmt.Printf("完成: %s\n", name)
        }(task)
    }

    fmt.Println("等待所有任务完成...")
    wg.Wait() // 阻塞，直到计数为 0
    fmt.Println("所有任务完成！")

    fmt.Println()
}

// 演示 goroutine 泄漏（常见陷阱）
func demonstrateGoroutineLeak() {
    fmt.Println("--- Goroutine 泄漏示例（仅演示，不实际运行泄漏代码）---")

    fmt.Println("⚠️  以下代码会导致 goroutine 泄漏：")
    fmt.Println()
    fmt.Println("❌ 错误示例：")
    fmt.Println(`go func() {
    ch := make(chan int)
    ch <- 1  // 没有接收者，goroutine 永远阻塞
}()`)

    fmt.Println()
    fmt.Println("✅ 正确做法：")
    fmt.Println(`// 确保有接收者
ch := make(chan int, 1) // 使用有缓冲 channel
go func() {
    ch <- 1
}()
<-ch  // 接收数据`)

    fmt.Println()
    fmt.Println("或者使用超时机制：")
    fmt.Println(`select {
case ch <- 1:
    // 发送成功
case <-time.After(time.Second):
    // 超时处理
}`)

    fmt.Println()
}
