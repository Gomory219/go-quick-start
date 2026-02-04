# 第九章：并发模型（Go 的核心竞争力）

## 📚 学习目标

通过本章学习，你将能够：

1. 理解 goroutine 和 channel 的使用
2. 掌握 CSP（通信顺序进程）模型
3. 理解 select 语句的使用
4. 掌握 sync 包的使用（Mutex、WaitGroup 等）
5. 理解 Go 并发与 Java 并发的差异

---

## 🎯 核心概念

### 1. Goroutine

Goroutine 是 Go 的轻量级线程。

```go
go func() {
    // 并发执行
}()
```

### 2. Channel

Channel 用于 goroutine 间通信。

```go
ch := make(chan int)
ch <- 1      // 发送
value := <-ch // 接收
```

### 3. Select

Select 用于多路复用。

```go
select {
case <-ch1:
    // ...
case <-ch2:
    // ...
}
```

### 4. Sync 包

- `Mutex`：互斥锁
- `RWMutex`：读写锁
- `WaitGroup`：等待组
- `Once`：只执行一次

---

## 📝 练习题

请查看 `exercises/` 目录下的练习题。

---

## 🚀 下一步

完成本章学习后，继续学习：

- **第十章**：IO 模型与标准库
- **第十一章**：综合实战项目
