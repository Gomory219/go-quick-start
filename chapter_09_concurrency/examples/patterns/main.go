package main

import (
    "fmt"
    "math/rand"
    "sync"
    "time"
)

// 演示常见的并发模式
//
// 本章展示 Go 中常用的并发模式：
// 1. Worker Pool - 工作池模式
// 2. Fan-out/Fan-in - 扇出/扇入模式
// 3. Pipeline - 管道模式
// 4. Future/Promise - 延迟计算模式
//
// 这些模式是 Go 并发编程的最佳实践
func main() {
    fmt.Println("=== 并发模式演示 ===\n")

    demonstrateWorkerPool()
    demonstrateFanOutFanIn()
    demonstratePipeline()
    demonstrateFuture()
    demonstrateRateLimiter()
}

// ========== Worker Pool 模式 ==========

// demonstrateWorkerPool 演示 Worker Pool 模式
// Worker Pool 是最常用的并发模式，用于限制并发数
// 与 Java 的 ExecutorService/ThreadPoolExecutor 类似
func demonstrateWorkerPool() {
    fmt.Println("--- Worker Pool 模式 ---")

    // 创建工作池
    pool := NewWorkerPool(3) // 3 个 worker

    // 启动工作池
    pool.Start()

    // 提交任务
    for i := 1; i <= 10; i++ {
        taskID := i
        pool.Submit(func() {
            processTask(taskID)
        })
    }

    // 等待所有任务完成
    pool.Wait()
    pool.Stop()

    fmt.Println("所有任务完成！\n")
}

// processTask 模拟任务处理
func processTask(id int) {
    duration := time.Duration(rand.Intn(100)+50) * time.Millisecond
    fmt.Printf("Task %d 开始，预计耗时 %v\n", id, duration)
    time.Sleep(duration)
    fmt.Printf("Task %d 完成\n", id)
}

// WorkerPool 工作池
type WorkerPool struct {
    workerCount int
    taskQueue   chan func()
    wg          sync.WaitGroup
}

// NewWorkerPool 创建新的工作池
func NewWorkerPool(workerCount int) *WorkerPool {
    return &WorkerPool{
        workerCount: workerCount,
        taskQueue:   make(chan func(), 100),
    }
}

// Start 启动工作池
func (p *WorkerPool) Start() {
    for i := 0; i < p.workerCount; i++ {
        p.wg.Add(1)
        go p.worker(i)
    }
}

// worker 工作函数
func (p *WorkerPool) worker(id int) {
    defer p.wg.Done()
    for task := range p.taskQueue {
        task()
    }
}

// Submit 提交任务
func (p *WorkerPool) Submit(task func()) {
    p.taskQueue <- task
}

// Wait 等待所有任务完成
func (p *WorkerPool) Wait() {
    close(p.taskQueue)
    p.wg.Wait()
}

// Stop 停止工作池
func (p *WorkerPool) Stop() {
    // Wait 方法已经关闭了 taskQueue
}

// ========== Fan-out/Fan-in 模式 ==========

// demonstrateFanOutFanIn 演示 Fan-out/Fan-in 模式
// Fan-out: 将任务分发给多个 goroutine 并行处理
// Fan-in: 将多个 goroutine 的结果聚合到一个 channel
func demonstrateFanOutFanIn() {
    fmt.Println("--- Fan-out/Fan-in 模式 ---")

    // 输入数据
    numbers := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}

    // Fan-out: 创建多个 worker
    const workerCount = 3
    inputs := make(chan int, len(numbers))
    outputs := make(chan int, len(numbers))

    // 启动 workers
    var wg sync.WaitGroup
    for i := 0; i < workerCount; i++ {
        wg.Add(1)
        go func(id int) {
            defer wg.Done()
            for n := range inputs {
                result := square(n)
                outputs <- result
                fmt.Printf("Worker %d: %d -> %d\n", id, n, result)
            }
        }(i)
    }

    // 启动 fan-in goroutine
    go func() {
        wg.Wait()
        close(outputs)
    }()

    // 发送输入数据
    for _, n := range numbers {
        inputs <- n
    }
    close(inputs)

    // Fan-in: 收集结果
    fmt.Println("\n结果:")
    for result := range outputs {
        fmt.Printf("%d ", result)
    }
    fmt.Println("\n")
}

// square 计算平方
func square(n int) int {
    time.Sleep(50 * time.Millisecond) // 模拟工作
    return n * n
}

// ========== Pipeline 模式 ==========

// demonstratePipeline 演示 Pipeline 模式
// Pipeline 通过连接多个 stage 处理数据，每个 stage 是一个 goroutine
// 类似于 Java Stream API 的链式操作
func demonstratePipeline() {
    fmt.Println("--- Pipeline 模式 ---")

    // 输入数据
    numbers := generate(1, 2, 3, 4, 5)

    // 创建 pipeline stages
    squared := squareStage(numbers)
    filtered := filterStage(squared)
    summed := sumStage(filtered)

    // 获取最终结果
    result := <-summed
    fmt.Printf("Pipeline 结果: %d\n", result)
    fmt.Println()
}

// generate 生成数字流
func generate(nums ...int) <-chan int {
    out := make(chan int)
    go func() {
        for _, n := range nums {
            out <- n
        }
        close(out)
    }()
    return out
}

// squareStage 计算平方
func squareStage(in <-chan int) <-chan int {
    out := make(chan int)
    go func() {
        for n := range in {
            out <- n * n
        }
        close(out)
    }()
    return out
}

// filterStage 过滤偶数
func filterStage(in <-chan int) <-chan int {
    out := make(chan int)
    go func() {
        for n := range in {
            if n%2 == 0 {
                out <- n
            }
        }
        close(out)
    }()
    return out
}

// sumStage 求和
func sumStage(in <-chan int) <-chan int {
    out := make(chan int)
    go func() {
        sum := 0
        for n := range in {
            sum += n
        }
        out <- sum
        close(out)
    }()
    return out
}

// ========== Future/Promise 模式 ==========

// demonstrateFuture 演示 Future/Promise 模式
// Future 表示一个可能尚未完成的异步操作结果
// 类似于 Java 的 CompletableFuture
func demonstrateFuture() {
    fmt.Println("--- Future/Promise 模式 ---")

    // 创建 future
    future := asyncOperation(100)

    fmt.Println("Future 已创建，继续执行其他工作...")

    // 做一些其他工作
    time.Sleep(50 * time.Millisecond)
    fmt.Println("其他工作完成")

    // 等待 future 完成
    result := future.Await()
    fmt.Printf("Future 结果: %d\n", result)

    // 带超时的 future
    future2 := asyncOperation(200)
    result2, ok := future2.AwaitWithTimeout(100 * time.Millisecond)
    if ok {
        fmt.Printf("Future2 结果: %d\n", result2)
    } else {
        fmt.Println("Future2 超时")
    }

    fmt.Println()
}

// Future 表示异步操作结果
type Future struct {
    result chan int
    done   bool
}

// NewFuture 创建新的 Future
func NewFuture() *Future {
    return &Future{
        result: make(chan int, 1),
        done:   false,
    }
}

// Complete 完成 Future
func (f *Future) Complete(value int) {
    if !f.done {
        f.done = true
        f.result <- value
    }
}

// Await 等待结果
func (f *Future) Await() int {
    return <-f.result
}

// AwaitWithTimeout 带超时等待
func (f *Future) AwaitWithTimeout(timeout time.Duration) (int, bool) {
    select {
    case value := <-f.result:
        return value, true
    case <-time.After(timeout):
        return 0, false
    }
}

// asyncOperation 异步操作
func asyncOperation(ms time.Duration) *Future {
    future := NewFuture()

    go func() {
        time.Sleep(ms)
        future.Complete(42)
    }()

    return future
}

// ========== 速率限制模式 ==========

// demonstrateRateLimiter 演示速率限制
// 使用 token bucket 模式限制请求速率
func demonstrateRateLimiter() {
    fmt.Println("--- 速率限制模式 ---")

    limiter := NewRateLimiter(3) // 每 100ms 最多 3 个请求

    for i := 1; i <= 10; i++ {
        go func(id int) {
            limiter.Wait()
            fmt.Printf("请求 %d 执行\n", id)
        }(i)
    }

    time.Sleep(500 * time.Millisecond)
    fmt.Println()
}

// RateLimiter 速率限制器
type RateLimiter struct {
    tokens chan struct{}
}

// NewRateLimiter 创建速率限制器
func NewRateLimiter(rate int) *RateLimiter {
    limiter := &RateLimiter{
        tokens: make(chan struct{}, rate),
    }

    // 填充 token
    for i := 0; i < rate; i++ {
        limiter.tokens <- struct{}{}
    }

    // 定期补充 token
    go limiter.refill()

    return limiter
}

// Wait 等待获取 token
func (l *RateLimiter) Wait() {
    <-l.tokens
}

// refill 定期补充 token
func (l *RateLimiter) refill() {
    ticker := time.NewTicker(100 * time.Millisecond)
    for range ticker.C {
        select {
        case l.tokens <- struct{}{}:
            // token 补充成功
        default:
            // token 池已满
        }
    }
}
