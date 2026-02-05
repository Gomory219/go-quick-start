package main

import (
    "context"
    "errors"
    "fmt"
    "net/http"
    "time"
)

// 演示 Context 的使用
//
// Context 是 Go 中用于控制请求生命周期的机制
// 主要用途：
// 1. 传递请求范围的值
// 2. 控制超时和取消
// 3. 跨 API 边界传递取消信号
//
// 与 Java 对比：
// Java: Future.cancel(), CompletableFuture.orTimeout()...
// Go: context.WithCancel(), context.WithTimeout()...
func main() {
    fmt.Println("=== Context 演示 ===\n")

    demonstrateContextBackground()
    demonstrateWithCancel()
    demonstrateWithTimeout()
    demonstrateWithDeadline()
    demonstrateWithValue()
    demonstrateContextInHTTP()
    demonstrateContextChain()
    demonstrateCancelDetection()
}

// 演示 Background 和 TODO Context
func demonstrateContextBackground() {
    fmt.Println("--- Background 和 TODO Context ---")

    // Background: 根 Context，永不取消
    bgCtx := context.Background()

    // TODO: 表示不知道该用什么 Context
    todoCtx := context.TODO()

    fmt.Printf("Background Context: %v\n", bgCtx)
    fmt.Printf("TODO Context: %v\n", todoCtx)
    fmt.Println("两者都永远不会被取消")

    fmt.Println()
}

// 演示可取消的 Context
func demonstrateWithCancel() {
    fmt.Println("--- WithCancel (可取消) ---")

    // 创建可取消的 Context
    ctx, cancel := context.WithCancel(context.Background())

    // 启动一个 goroutine
    done := make(chan bool)
    go func() {
        for {
            select {
            case <-ctx.Done():
                fmt.Println("收到取消信号，goroutine 退出")
                done <- true
                return
            default:
                fmt.Println("工作中...")
                time.Sleep(200 * time.Millisecond)
            }
        }
    }()

    // 等待一段时间后取消
    time.Sleep(600 * time.Millisecond)
    fmt.Println("调用 cancel()")
    cancel()

    // 等待 goroutine 退出
    <-done

    fmt.Println()
}

// 演示带超时的 Context
func demonstrateWithTimeout() {
    fmt.Println("--- WithTimeout (超时) ---")

    // 创建 1 秒超时的 Context
    ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
    defer cancel() // 重要：即使超时也要释放资源

    done := make(chan bool)
    go func() {
        for {
            select {
            case <-ctx.Done():
                if errors.Is(ctx.Err(), context.DeadlineExceeded) {
                    fmt.Println("超时！")
                } else if errors.Is(ctx.Err(), context.Canceled) {
                    fmt.Println("被取消！")
                }
                done <- true
                return
            default:
                fmt.Println("处理中...")
                time.Sleep(300 * time.Millisecond)
            }
        }
    }()

    <-done

    fmt.Println()
}

// 演示带截止时间的 Context
func demonstrateWithDeadline() {
    fmt.Println("--- WithDeadline (截止时间) ---")

    // 设置 500ms 后的截止时间
    deadline := time.Now().Add(500 * time.Millisecond)
    ctx, cancel := context.WithDeadline(context.Background(), deadline)
    defer cancel()

    fmt.Printf("截止时间: %v\n", deadline)
    fmt.Printf("剩余时间: %v\n", time.Until(deadline))

    done := make(chan bool)
    go func() {
        for {
            select {
            case <-ctx.Done():
                fmt.Println("到达截止时间！")
                done <- true
                return
            default:
                fmt.Printf("工作中... 剩余时间: %v\n", time.Until(deadline))
                time.Sleep(150 * time.Millisecond)
            }
        }
    }()

    <-done

    fmt.Println()
}

// 演示带值的 Context
// 用于传递请求范围的值（如用户 ID、追踪 ID 等）
func demonstrateWithValue() {
    fmt.Println("--- WithValue (传递值) ---")

    // 创建带值的 Context
    ctx := context.WithValue(context.Background(), "userID", "12345")
    ctx = context.WithValue(ctx, "requestID", "req-001")

    // 获取值
    if userID := ctx.Value("userID"); userID != nil {
        fmt.Printf("UserID: %v\n", userID)
    }
    if requestID := ctx.Value("requestID"); requestID != nil {
        fmt.Printf("RequestID: %v\n", requestID)
    }

    // 尝试获取不存在的值
    if value := ctx.Value("nonexistent"); value != nil {
        fmt.Printf("存在的值: %v\n", value)
    } else {
        fmt.Println("不存在的键返回 nil")
    }

    fmt.Println()
}

// 演示 Context 在 HTTP 请求中的使用
func demonstrateContextInHTTP() {
    fmt.Println("--- Context 在 HTTP 请求中 ---")

    // 创建带超时的 Context
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    // 创建带 Context 的 HTTP 请求
    req, err := http.NewRequestWithContext(ctx, "GET", "https://httpbin.org/delay/2", nil)
    if err != nil {
        fmt.Printf("创建请求失败: %v\n", err)
        return
    }

    // 发送请求
    client := &http.Client{}
    start := time.Now()
    resp, err := client.Do(req)
    duration := time.Since(start)

    if err != nil {
        fmt.Printf("请求失败: %v\n", err)
    } else {
        defer resp.Body.Close()
        fmt.Printf("请求成功，耗时: %v\n", duration)
    }

    fmt.Println()
}

// 演示 Context 链式传递
// Context 可以传递，但不能被修改
func demonstrateContextChain() {
    fmt.Println("--- Context 链式传递 ---")

    // 创建根 Context
    ctx := context.Background()

    // 链式添加值和超时
    ctx = context.WithValue(ctx, "service", "demo")
    ctx = context.WithValue(ctx, "version", "1.0")
    ctx, cancel := context.WithTimeout(ctx, 1*time.Second)
    defer cancel()

    // 传递给函数
    processRequest(ctx)

    fmt.Println()
}

// processRequest 模拟处理请求
func processRequest(ctx context.Context) {
    fmt.Printf("Service: %v\n", ctx.Value("service"))
    fmt.Printf("Version: %v\n", ctx.Value("version"))

    select {
    case <-time.After(500 * time.Millisecond):
        fmt.Println("处理完成")
    case <-ctx.Done():
        fmt.Printf("请求被取消: %v\n", ctx.Err())
    }
}

// 演示检测取消状态
func demonstrateCancelDetection() {
    fmt.Println("--- 检测取消状态 ---")

    ctx, cancel := context.WithCancel(context.Background())

    done := make(chan bool)
    go func() {
        for {
            select {
            case <-ctx.Done():
                err := ctx.Err()
                if errors.Is(err, context.Canceled) {
                    fmt.Println("被显式取消")
                } else if errors.Is(err, context.DeadlineExceeded) {
                    fmt.Println("超时取消")
                }
                done <- true
                return
            default:
                // 正常工作
                time.Sleep(100 * time.Millisecond)
            }
        }
    }()

    time.Sleep(300 * time.Millisecond)
    cancel()
    <-done

    fmt.Println()
}

// 演示多个 Context 的组合
func demonstrateMultipleContexts() {
    fmt.Println("--- 多个 Context 组合 ---")

    // 创建两个独立的 Context
    ctx1, cancel1 := context.WithTimeout(context.Background(), 2*time.Second)
    defer cancel1()

    ctx2, cancel2 := context.WithCancel(context.Background())

    // 模拟：无论哪个 Context 先完成，都停止工作
    done := make(chan bool)
    go func() {
        select {
        case <-ctx1.Done():
            fmt.Printf("Context1 完成: %v\n", ctx1.Err())
        case <-ctx2.Done():
            fmt.Printf("Context2 完成: %v\n", ctx2.Err())
        }
        done <- true
    }()

    // 1 秒后取消 Context2
    time.Sleep(1 * time.Second)
    cancel2()

    <-done

    fmt.Println()
}

// 演示 Context 在并发任务中的使用
func demonstrateContextInConcurrency() {
    fmt.Println("--- Context 在并发任务中 ---")

    ctx, cancel := context.WithCancel(context.Background())

    // 启动多个 worker
    workers := 5
    done := make(chan bool, workers)

    for i := 0; i < workers; i++ {
        go worker(ctx, i, done)
    }

    // 等待一段时间后取消所有 worker
    time.Sleep(500 * time.Millisecond)
    fmt.Println("取消所有 worker...")
    cancel()

    // 等待所有 worker 完成
    for i := 0; i < workers; i++ {
        <-done
    }

    fmt.Println("所有 worker 已退出")
    fmt.Println()
}

// worker 模拟工作函数
func worker(ctx context.Context, id int, done chan<- bool) {
    for {
        select {
        case <-ctx.Done():
            fmt.Printf("Worker %d 退出\n", id)
            done <- true
            return
        default:
            // 模拟工作
            time.Sleep(100 * time.Millisecond)
        }
    }
}

// 演示 Context 的最佳实践
func demonstrateBestPractices() {
    fmt.Println("--- Context 最佳实践 ---")

    fmt.Println("1. Context 应该作为第一个参数传递")
    fmt.Println("   func DoSomething(ctx context.Context, ...) error")

    fmt.Println("\n2. 永远不要将 nil Context 传递给函数")
    fmt.Println("   使用 context.Background() 或 context.TODO()")

    fmt.Println("\n3. WithCancel/WithTimeout 返回的 cancel 函数必须调用")
    fmt.Println("   ctx, cancel := context.WithTimeout(...)")
    fmt.Println("   defer cancel()")

    fmt.Println("\n4. Context 应该贯穿整个调用链")
    fmt.Println("   Handler -> Service -> Repository -> Database")

    fmt.Println("\n5. 不要将 Context 存储在结构体中")
    fmt.Println("   除非是明确的生命周期管理者（如 HTTP Server）")

    fmt.Println()
}
