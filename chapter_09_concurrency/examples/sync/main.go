package main

import (
    "fmt"
    "sync"
    "sync/atomic"
    "time"
)

// 演示 Sync 包的使用
//
// Sync 包提供了各种同步原语，用于在共享内存场景下安全访问数据
// 与 Java 对比：
// - Mutex ≈ ReentrantLock
// - RWMutex ≈ ReentrantReadWriteLock
// - WaitGroup ≈ CountDownLatch
// - Once ≈ 单例模式的双重检查锁定
func main() {
    fmt.Println("=== Sync 包演示 ===\n")

    demonstrateMutex()
    demonstrateRWMutex()
    demonstrateWaitGroup()
    demonstrateOnce()
    demonstrateAtomic()
    demonstratePool()
}

// 演示 Mutex（互斥锁）的使用
func demonstrateMutex() {
    fmt.Println("--- Mutex（互斥锁）---")

    var mu sync.Mutex
    var counter int

    // 启动多个 goroutine 并发增加计数器
    for i := 0; i < 1000; i++ {
        go func() {
            mu.Lock()         // 获取锁
            defer mu.Unlock() // 使用 defer 确保锁会被释放

            counter++         // 临界区：安全的操作
        }()
    }

    // 等待所有 goroutine 完成
    time.Sleep(100 * time.Millisecond)
    fmt.Printf("最终计数器值: %d\n", counter)

    fmt.Println()
}

// 演示不使用锁的问题
func demonstrateMutexRaceCondition() {
    fmt.Println("--- 互斥锁：竞态条件演示 ---")

    var unsafeCounter int
    var safeCounter int
    var mu sync.Mutex

    // 不安全的计数（会发生竞态）
    for i := 0; i < 1000; i++ {
        go func() {
            unsafeCounter++ // ⚠️ 不安全，多个 goroutine 同时修改
        }()
    }

    // 安全的计数
    for i := 0; i < 1000; i++ {
        go func() {
            mu.Lock()
            defer mu.Unlock()
            safeCounter++ // ✅ 安全
        }()
    }

    time.Sleep(100 * time.Millisecond)
    fmt.Printf("不安全计数器: %d（可能 < 1000）\n", unsafeCounter)
    fmt.Printf("安全计数器: %d（应为 1000）\n", safeCounter)

    fmt.Println()
}

// 演示 RWMutex（读写锁）的使用
// 读写锁允许多个读操作同时进行，但写操作是互斥的
// 适用于读多写少的场景
func demonstrateRWMutex() {
    fmt.Println("--- RWMutex（读写锁）---")

    var mu sync.RWMutex
    var data map[string]string = make(map[string]string)

    // 写操作（使用 Lock/Unlock，排他）
    go func() {
        mu.Lock()
        data["key1"] = "value1"
        data["key2"] = "value2"
        mu.Unlock()
        fmt.Println("写操作完成")
    }()

    time.Sleep(50 * time.Millisecond)

    // 多个读操作（使用 RLock/RUnlock，共享）
    for i := 1; i <= 3; i++ {
        go func(id int) {
            mu.RLock()
            defer mu.RUnlock()
            fmt.Printf("读操作 %d: key1 = %s\n", id, data["key1"])
        }(i)
    }

    time.Sleep(100 * time.Millisecond)

    fmt.Println()
}

// 演示 WaitGroup（等待组）的使用
// WaitGroup 用于等待一组 goroutine 完成
// 类似于 Java 的 CountDownLatch
func demonstrateWaitGroup() {
    fmt.Println("--- WaitGroup（等待组）---")

    var wg sync.WaitGroup

    const numWorkers = 5

    for i := 1; i <= numWorkers; i++ {
        wg.Add(1) // 增加 WaitGroup 计数

        go func(id int) {
            defer wg.Done() // 完成时减少计数

            fmt.Printf("Worker %d 开始工作\n", id)
            time.Sleep(100 * time.Millisecond)
            fmt.Printf("Worker %d 完成工作\n", id)
        }(i)
    }

    fmt.Println("等待所有 worker 完成...")
    wg.Wait() // 阻塞，直到计数为 0
    fmt.Println("所有 worker 完成！")

    fmt.Println()
}

// 演示 WaitGroup 的常见用法模式
func demonstrateWaitGroupPattern() {
    fmt.Println("--- WaitGroup 常用模式 ---")

    tasks := []string{"任务A", "任务B", "任务C", "任务D"}

    var wg sync.WaitGroup
    results := make(chan string, len(tasks))

    for _, task := range tasks {
        wg.Add(1)

        go func(name string) {
            defer wg.Done()

            // 模拟任务执行
            time.Sleep(50 * time.Millisecond)
            results <- name + " 完成"
        }(task)
    }

    // 启动一个 goroutine 等待所有任务完成后关闭结果 channel
    go func() {
        wg.Wait()
        close(results)
    }()

    // 收集结果
    for result := range results {
        fmt.Println(result)
    }

    fmt.Println()
}

// 演示 Once（只执行一次）的使用
// Once 确保某个操作只执行一次，无论被调用多少次
// 常用于单例模式的初始化
func demonstrateOnce() {
    fmt.Println("--- Once（只执行一次）---")

    var once sync.Once
    var callCount int

    doSomething := func() {
        callCount++
        fmt.Println("函数执行")
    }

    // 调用多次
    once.Do(doSomething)
    once.Do(doSomething)
    once.Do(doSomething)

    fmt.Printf("函数被调用了 %d 次\n", callCount) // 应该是 1

    fmt.Println()
}

// 演示 Once 实现单例模式
func demonstrateOnceSingleton() {
    fmt.Println("--- Once 单例模式 ---")

    // 获取三次单例实例
    instance1 := GetInstance()
    instance2 := GetInstance()
    instance3 := GetInstance()

    // 验证是否是同一个实例
    fmt.Printf("instance1 == instance2: %v\n", instance1 == instance2)
    fmt.Printf("instance2 == instance3: %v\n", instance2 == instance3)

    fmt.Println()
}

// GetInstance 获取单例实例
var instance *Singleton
var once sync.Once

// GetInstance 使用 once 确保只创建一次
func GetInstance() *Singleton {
    once.Do(func() {
        instance = &Singleton{ID: "singleton-001"}
        fmt.Println("创建新实例")
    })
    return instance
}

// Singleton 单例类型
type Singleton struct {
    ID string
}

// 演示 Atomic（原子操作）的使用
// 原子操作比锁更轻量级，适用于简单的数值操作
func demonstrateAtomic() {
    fmt.Println("--- Atomic（原子操作）---")

    var counter int64

    // 使用原子操作增加计数器
    for i := 0; i < 1000; i++ {
        go func() {
            atomic.AddInt64(&counter, 1)
        }()
    }

    time.Sleep(100 * time.Millisecond)

    // 使用原子操作读取
    value := atomic.LoadInt64(&counter)
    fmt.Printf("原子操作计数器: %d\n", value)

    // 比较交换 (Compare-And-Swap)
    var oldValue int64 = 0
    swapped := atomic.CompareAndSwapInt64(&oldValue, 0, 100)
    fmt.Printf("CAS 操作: 成功=%v, 新值=%d\n", swapped, oldValue)

    // 存储/加载
    atomic.StoreInt64(&counter, 200)
    loaded := atomic.LoadInt64(&counter)
    fmt.Printf("Store/Load: %d\n", loaded)

    fmt.Println()
}

// 演示 Pool（对象池）的使用
// Pool 用于临时对象的缓存和复用，减少 GC 压力
func demonstratePool() {
    fmt.Println("--- Pool（对象池）---")

    // 创建一个对象池
    pool := sync.Pool{
        New: func() interface{} {
            fmt.Println("创建新对象")
            return &Buffer{data: make([]byte, 0, 1024)}
        },
    }

    // 从池中获取对象
    buf1 := pool.Get().(*Buffer)
    buf1.data = append(buf1.data, []byte("Hello")...)
    fmt.Printf("buf1: %s\n", buf1.data)

    // 将对象放回池中
    pool.Put(buf1)

    // 再次获取，可能复用之前放回的对象
    buf2 := pool.Get().(*Buffer)
    fmt.Printf("buf2 length: %d\n", len(buf2.data))
    pool.Put(buf2)

    // 并发使用对象池
    for i := 0; i < 3; i++ {
        go func(id int) {
            buf := pool.Get().(*Buffer)
            fmt.Printf("Goroutine %d 获取 buffer\n", id)
            time.Sleep(50 * time.Millisecond)
            pool.Put(buf)
        }(i)
    }

    time.Sleep(200 * time.Millisecond)
    fmt.Println()
}

// Buffer 简单的缓冲区类型
type Buffer struct {
    data []byte
}
