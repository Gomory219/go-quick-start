# Chapter 09 - 并发模型（Go 的核心竞争力）

## 📚 学习目标

- 理解 goroutine 的概念和使用方式
- 掌握 channel 的通信机制
- 理解 CSP（通信顺序进程）并发模型
- 掌握 select 语句的多路复用
- 掌握 sync 包的使用（Mutex、WaitGroup、Once、atomic）
- 避免常见的并发陷阱

---

## 🎯 核心概念

### 1. Goroutine

Goroutine 是 Go 的轻量级线程，由 Go 运行时管理。与系统线程相比，goroutine 占用的资源更少，启动更快。

#### 1.1 创建 Goroutine

```go
// 使用 go 关键字启动 goroutine
go func() {
    fmt.Println("在 goroutine 中执行")
}()

// 启动一个命名函数
go myFunction()

// 启动带参数的函数
go myFunctionWithArgs("hello", 123)
```

#### 1.2 Goroutine vs Java Thread

| 特性 | Java Thread | Go Goroutine |
|------|--------------|--------------|
| 栈大小 | 默认 1MB | 初始 2KB，动态增长 |
| 创建成本 | 高（系统调用） | 极低 |
| 切换成本 | 高（内核态） | 低（用户态） |
| 数量限制 | 几千个 | 百万个 |
| 调度 | 操作系统调度 | Go 调度器（M:N 模型） |

#### 1.3 Goroutine 调度模型

Go 使用 **M:N 调度模型**：
- M 个 goroutine 映射到 N 个 OS 线程
- Go 调度器负责在多个 goroutine 之间切换
- 当 goroutine 阻塞时，调度器会自动切换到其他 goroutine

```go
// 演示多个 goroutine 并发执行
func main() {
    for i := 0; i < 10; i++ {
        go func(n int) {
            fmt.Printf("Goroutine %d\n", n)
        }(i)
    }
    // 主 goroutine 退出，其他 goroutine 也会退出
    time.Sleep(time.Second) // 等待 goroutine 完成
}
```

---

### 2. Channel

Channel 是 goroutine 之间通信的主要方式，遵循 "不要通过共享内存来通信，而要通过通信来共享内存" 的原则。

#### 2.1 创建和使用 Channel

```go
// 创建无缓冲 channel（同步 channel）
ch := make(chan int)

// 发送数据（阻塞，直到有接收者）
ch <- 42

// 接收数据（阻塞，直到有发送者）
value := <-ch

// 关闭 channel
close(ch)

// 接收时检查 channel 是否关闭
value, ok := <-ch  // ok 为 false 表示 channel 已关闭
```

#### 2.2 有缓冲 Channel

```go
// 创建缓冲大小为 5 的 channel
ch := make(chan string, 5)

// 缓冲 channel 不阻塞（直到缓冲满）
ch <- "hello"  // 不会阻塞
ch <- "world"  // 不会阻塞

// 缓冲满后，发送会阻塞
// ch <- "full"  // 如果缓冲已满，会阻塞

// 接收不会阻塞（直到缓冲空）
value := <-ch
```

#### 2.3 Channel 方向

```go
// 只发送 channel
func sender(ch chan<- int) {
    ch <- 1
    // <-ch  // 编译错误：不能从只发送 channel 接收
}

// 只接收 channel
func receiver(ch <-chan int) {
    value := <-ch
    // ch <- 1  // 编译错误：不能向只接收 channel 发送
}

// 双向 channel
func both(ch chan int) {
    ch <- 1
    value := <-ch
}
```

#### 2.4 Range Channel

```go
// 使用 range 遍历 channel（直到 channel 关闭）
ch := make(chan int, 3)
ch <- 1
ch <- 2
ch <- 3
close(ch)

for value := range ch {
    fmt.Println(value)
}
// 输出：1, 2, 3
```

---

### 3. Select

Select 用于同时监听多个 channel 操作，类似于 Java 的 NIO Selector 或多路复用。

#### 3.1 基本 Select

```go
select {
case v := <-ch1:
    fmt.Println("从 ch1 接收:", v)
case v := <-ch2:
    fmt.Println("从 ch2 接收:", v)
case ch3 <- 1:
    fmt.Println("发送到 ch3")
default:
    fmt.Println("没有 channel 准备好")
}
```

**重要规则：**
- select 会随机选择一个已准备的 case
- 如果所有 case 都没准备好，执行 default（如果有）
- 如果没有 default 且所有 case 都没准备好，select 会阻塞

#### 3.2 超时控制

```go
select {
case result := <-ch:
    fmt.Println("收到结果:", result)
case <-time.After(time.Second):
    fmt.Println("超时")
}
```

#### 3.3 退出信号

```go
done := make(chan struct{})

go func() {
    for {
        select {
        case <-done:
            fmt.Println("收到退出信号")
            return
        default:
            // 正常工作
        }
    }
}()

time.Sleep(time.Second)
close(done)
```

---

### 4. Sync 包

当需要共享内存时，使用 sync 包提供的同步原语。

#### 4.1 Mutex（互斥锁）

```go
var mu sync.Mutex
var counter int

func increment() {
    mu.Lock()         // 获取锁
    defer mu.Unlock() // 确保释放锁

    counter++
}
```

**与 Java 对比：**

| Java | Go |
|------|-----|
| `synchronized` | `mu.Lock() / mu.Unlock()` |
| `ReentrantLock` | `sync.Mutex` |
| `tryLock()` | `mu.TryLock()` |

#### 4.2 RWMutex（读写锁）

```go
var mu sync.RWMutex
var data map[string]string

func read(key string) string {
    mu.RLock()         // 获取读锁（允许多个读）
    defer mu.RUnlock()
    return data[key]
}

func write(key, value string) {
    mu.Lock()          // 获取写锁（排他）
    defer mu.Unlock()
    data[key] = value
}
```

#### 4.3 WaitGroup（等待组）

```go
var wg sync.WaitGroup

for i := 0; i < 5; i++ {
    wg.Add(1) // 增加等待计数

    go func(n int) {
        defer wg.Done() // 完成时减少计数

        fmt.Printf("Goroutine %d\n", n)
    }(i)
}

wg.Wait() // 等待所有 goroutine 完成
fmt.Println("所有 goroutine 完成")
```

**与 Java 对比：**
- Java: `CountDownLatch` 或 `join()`
- Go: `WaitGroup`

#### 4.4 Once（只执行一次）

```go
var once sync.Once
var instance *Singleton

func GetInstance() *Singleton {
    once.Do(func() {
        instance = &Singleton{}
    })
    return instance
}
```

**与 Java 对比：**
- Java: 双重检查锁定的单例模式
- Go: `sync.Once` 更简洁

#### 4.5 Atomic（原子操作）

```go
import "sync/atomic"

var counter int64

func increment() {
    atomic.AddInt64(&counter, 1)
}

func get() int64 {
    return atomic.LoadInt64(&counter)
}
```

---

## 🆚 与 Java 对比

### 并发模型

| 特性 | Java | Go |
|------|------|-----|
| 模型 | 共享内存 + 锁 | CSP（通信） |
| 并发单元 | Thread | Goroutine |
| 通信方式 | 共享变量 | Channel |
| 同步 | synchronized/lock | Channel + sync |

### 并发原语

| Java | Go |
|------|-----|
| `Thread` | `goroutine` |
| `synchronized` | `Mutex` |
| `ReentrantLock` | `Mutex/RWMutex` |
| `CountDownLatch` | `WaitGroup` |
| `ExecutorService` | `Worker Pool` |
| `Future/CompletableFuture` | `Channel` |
| `BlockingQueue` | `Channel` |

---

## ⚠️ 易踩坑说明

### 坑 1：Goroutine 泄漏

```go
// ❌ 错误：goroutine 永远阻塞
func bad() {
    ch := make(chan int)
    go func() {
        ch <- 1  // 没有接收者，永远阻塞
    }()
    // ch 的接收者永远不会来，goroutine 泄漏
}

// ✅ 正确：确保有接收者
func good() {
    ch := make(chan int)
    go func() {
        ch <- 1
    }()
    value := <-ch  // 接收数据
}
```

### 坑 2：Channel 死锁

```go
// ❌ 错误：在主 goroutine 向无缓冲 channel 发送
func bad() {
    ch := make(chan int)
    ch <- 1  // 死锁：没有接收者
}

// ✅ 正确：使用有缓冲 channel 或 goroutine
func good() {
    ch := make(chan int, 1) // 有缓冲
    ch <- 1  // 不会阻塞
}

// ✅ 或使用 goroutine
func good2() {
    ch := make(chan int)
    go func() {
        ch <- 1
    }()
    <-ch
}
```

### 坑 3：关闭已关闭的 Channel

```go
// ❌ 错误：重复关闭 channel 会 panic
ch := make(chan int)
close(ch)
close(ch)  // panic: close of closed channel

// ✅ 正确：只关闭一次，或使用 defer
func good() {
    ch := make(chan int)
    defer close(ch)  // 确保只关闭一次
    ch <- 1
}
```

### 坑 4：WaitGroup 计数错误

```go
// ❌ 错误：Add 和 Done 不匹配
var wg sync.WaitGroup

func bad() {
    wg.Add(2)
    go func() {
        defer wg.Done()
        // 只调用一次 Done，但 Add 了 2
    }()
    wg.Wait()  // 永久等待
}

// ✅ 正确：确保 Add 和 Done 匹配
func good() {
    wg.Add(2)
    go func() {
        defer wg.Done()
        // ...
    }()
    go func() {
        defer wg.Done()
        // ...
    }()
    wg.Wait()
}
```

### 坑 5：向已关闭的 Channel 发送

```go
// ❌ 错误：向已关闭的 channel 发送会 panic
ch := make(chan int)
close(ch)
ch <- 1  // panic: send on closed channel

// ✅ 正确：发送前检查或使用 select
func good() {
    ch := make(chan int)
    select {
    case ch <- 1:
        // 发送成功
    default:
        // channel 已关闭或缓冲满
    }
}
```

---

## 🔍 Java 工程师常见误区

### 误区 1：认为 Goroutine 就是线程

**错误理解：** Goroutine 就是操作系统线程

**正确理解：** Goroutine 是用户态的轻量级线程
- 多个 goroutine 可以运行在一个 OS 线程上
- Goroutine 的切换完全由 Go 调度器控制
- 创建成本远低于 OS 线程

### 误区 2：过度使用锁

**错误理解：** 像在 Java 中一样，习惯性地使用锁保护共享变量

**正确理解：** Go 推荐使用 channel 通信
- 优先考虑 channel 而不是共享内存
- 只在必要时使用 mutex
- 代码更清晰，减少死锁风险

### 误区 3：忽略 goroutine 的生命周期

**错误理解：** goroutine 会一直运行直到任务完成

**正确理解：** 需要显式控制 goroutine 的退出
- 使用 context 或 channel 发送退出信号
- 避免 goroutine 泄漏
- 主 goroutine 退出时，子 goroutine 也会退出

### 误区 4：WaitGroup 的使用时机

**错误理解：** 像 Java 的 join() 一样使用 WaitGroup

**正确理解：** WaitGroup 需要在启动 goroutine 之前调用 Add
- 在 main 函数中先 Add，再启动 goroutine
- 确保在 goroutine 中调用 Done
- 注意 Add 和 Done 的计数匹配

---

## 📝 练习题

请前往 `exercise/` 目录完成练习：

- ⭐ **练习 1**：使用 goroutine 并发处理任务
- ⭐⭐ **练习 2**：使用 channel 进行 goroutine 间通信
- ⭐⭐ **练习 3**：使用 select 处理多个 channel
- ⭐⭐⭐ **练习 4**：使用 WaitGroup 等待多个 goroutine
- ⭐⭐⭐ **练习 5**：综合并发练习（Worker Pool）

---

## 🚀 下一步

完成本章学习后，继续学习：

- **Chapter 10**：IO 模型与标准库
- **Chapter 11**：综合实战项目
