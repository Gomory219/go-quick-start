# Chapter 09 练习题

## 练习 1: 使用 Goroutine 并发处理任务 ⭐

### 题目描述

使用 goroutine 并发处理一组数字任务，练习 goroutine 的基本使用。

### 要求

1. 创建一个函数 `processNumber(n int)`，输出数字并休眠 50ms

2. 在 `main` 函数中：
   - 创建 1-10 的数字列表
   - 使用 goroutine 并发处理每个数字
   - 使用 `time.Sleep` 或 `WaitGroup` 确保所有 goroutine 完成

3. 输出示例：
   ```
   开始并发处理 1-10...
   处理: 3
   处理: 1
   ...
   所有任务完成
   ```

### 提示

- 使用 `go processNumber(n)` 启动 goroutine
- 建议使用 `sync.WaitGroup` 而不是 `time.Sleep`
- `WaitGroup` 的使用顺序：`Add` -> 启动 goroutine -> `Wait`

### 学习目标

- 掌握 goroutine 的创建
- 理解 goroutine 的并发特性
- 掌握 WaitGroup 的使用

---

## 练习 2: 使用 Channel 进行 Goroutine 间通信 ⭐⭐

### 题目描述

创建生产者-消费者模式，使用 channel 在 goroutine 间传递数据。

### 要求

1. 创建 `producer(ch chan<- int)` 函数，发送 1-10 的数字到 channel

2. 创建 `consumer(ch <-chan int)` 函数，从 channel 接收数字并输出

3. 在 `main` 函数中：
   - 创建 channel
   - 启动 producer 和 consumer goroutine
   - 等待完成

4. 输出示例：
   ```
   生产: 1
   消费: 1
   生产: 2
   消费: 2
   ...
   生产完成
   消费完成
   ```

### 提示

- producer 发送完成后关闭 channel
- consumer 使用 `for v := range ch` 遍历 channel
- 使用 `sync.WaitGroup` 或额外的 channel 等待两个 goroutine 完成

### 学习目标

- 掌握 channel 的创建和使用
- 理解 channel 的关闭和 range 遍历
- 理解生产者-消费者模式

---

## 练习 3: 使用 Select 处理多个 Channel ⭐⭐

### 题目描述

使用 select 语句同时监听多个 channel，并实现超时控制。

### 要求

1. 创建两个 channel：`fastCh` 和 `slowCh`

2. 启动两个 goroutine：
   - `fastCh`: 100ms 后发送 "快速消息"
   - `slowCh`: 300ms 后发送 "慢速消息"

3. 使用 select 监听：
   - `fastCh`
   - `slowCh`
   - 超时（200ms）

4. 输出哪个 channel 先就绪或超时

### 提示

- 使用 `select { case ... }` 语法
- 使用 `time.After(time.Duration)` 实现超时
- 只需要等待第一个就绪的 case

### 学习目标

- 掌握 select 的基本语法
- 理解 select 的随机选择特性
- 掌握使用 select 实现超时

---

## 练习 4: 使用 WaitGroup 等待多个 Goroutine ⭐⭐⭐

### 题目描述

创建一个并发下载器，使用 WaitGroup 等待多个下载任务完成。

### 要求

1. 创建 `downloadFile(url string, wg *WaitGroup)` 函数：
   - 输出下载开始信息
   - 模拟下载（休眠随机时间）
   - 输出下载完成信息
   - 调用 `wg.Done()`

2. 在 `main` 函数中：
   - 定义 URL 列表
   - 对每个 URL 启动一个下载 goroutine
   - 等待所有下载完成
   - 输出总耗时

3. 输出示例：
   ```
   开始下载: url1
   开始下载: url2
   下载完成: url2
   下载完成: url1
   ...
   所有下载完成，总耗时: XXXms
   ```

### 提示

- 使用 `wg.Add(n)` 增加计数
- 在 goroutine 中使用 `defer wg.Done()`
- 在 main 中使用 `wg.Wait()` 等待
- 使用 `time.Since()` 计算耗时

### 学习目标

- 掌握 WaitGroup 的正确使用
- 理解并发任务的性能优势
- 练习错误处理和超时控制

---

## 练习 5: 综合并发练习（Worker Pool）⭐⭐⭐

### 题目描述

实现一个 Worker Pool，固定数量的 worker 并发处理任务队列。

### 要求

1. 定义结构体：
   ```go
   type Task struct {
       ID   int
       Name string
   }

   type WorkerPool struct {
       workerCount int
       tasks       chan Task
       results     chan string
   }
   ```

2. 实现 `WorkerPool` 方法：
   - `NewWorkerPool(count int) *WorkerPool` - 创建工作池
   - `Start()` - 启动 worker goroutine
   - `Submit(task Task)` - 提交任务
   - `Wait()` - 等待所有任务完成

3. 在 `main` 函数中：
   - 创建 3 个 worker 的池
   - 提交 10 个任务
   - 收集并输出结果

4. 每个任务模拟耗时 100ms

### 提示

- 使用 `for task := range tasks` 接收任务
- 使用 `sync.WaitGroup` 等待所有 worker 完成
- worker 处理完任务后发送结果到 results channel
- `Wait()` 方法需要先关闭 tasks channel，然后等待 worker，再关闭 results

### 学习目标

- 掌握 Worker Pool 模式
- 理解如何限制并发数
- 综合运用 goroutine、channel、WaitGroup

---

## 提交说明

请将完成的练习代码提交到对应目录：

- 练习 1: `exercise/exec_01/main.go`
- 练习 2: `exercise/exec_02/main.go`
- 练习 3: `exercise/exec_03/main.go`
- 练习 4: `exercise/exec_04/main.go`
- 练习 5: `exercise/exec_05/main.go`

确保所有代码可以编译运行：
```bash
cd exercise/exec_01
go run main.go
```
