# Chapter 11 练习题

## 练习 1: 实现单线程爬虫 ⭐

### 题目描述

实现一个简单的单线程网页爬虫，练习 HTTP 请求和结果处理。

### 要求

1. 创建 `SimpleCrawler` 结构体：
   - 包含 `client *http.Client`

2. 实现 `Fetch(url string) (*CrawlResult, error)` 方法：
   - 使用 http.Client 发送 GET 请求
   - 记录状态码和响应时间
   - 返回结果

3. 在 `main` 中：
   - 接收命令行参数（URL 列表）
   - 依次爬取每个 URL
   - 输出结果统计

### 提示

- 使用 `time.Since()` 计算响应时间
- 使用 `defer resp.Body.Close()` 关闭响应体
- 使用 `fmt.Printf` 格式化输出

### 学习目标

- 掌握 HTTP 客户端的基本使用
- 理解响应时间测量
- 练习命令行参数处理

---

## 练习 2: 添加 goroutine 并发支持 ⭐⭐

### 题目描述

在单线程爬虫的基础上，添加 goroutine 并发支持。

### 要求

1. 修改 `SimpleCrawler`，添加并发方法：

   ```go
   func (c *SimpleCrawler) CrawlConcurrent(urls []string, concurrency int) []*CrawlResult
   ```

2. 使用 goroutine 并发爬取：
   - 限制并发数为 `concurrency`
   - 使用 channel 传递 URL
   - 使用 channel 收集结果

3. 对比单线程和并发的性能差异

### 提示

- 使用 `make(chan *CrawlResult, len(urls))` 创建有缓冲 channel
- 使用 `sync.WaitGroup` 等待所有 goroutine 完成
- 使用信号量模式限制并发数

### 学习目标

- 掌握 goroutine 的并发使用
- 理解 channel 的通信机制
- 掌握 WaitGroup 的使用

---

## 练习 3: 添加 channel 通信和结果收集 ⭐⭐⭐

### 题目描述

实现完整的 Worker Pool，包含任务分发和结果收集。

### 要求

1. 定义结构体：

   ```go
   type Task struct {
       URL string
   }

   type Result struct {
       URL        string
       StatusCode int
       Duration   time.Duration
       Error      error
   }

   type WorkerPool struct {
       workerCount int
       tasks       chan Task
       results     chan Result
       wg          sync.WaitGroup
   }
   ```

2. 实现 WorkerPool 方法：
   - `NewWorkerPool(count int) *WorkerPool`
   - `Start()` - 启动 worker goroutine
   - `Submit(task Task)` - 提交任务
   - `Close()` - 关闭任务队列
   - `Wait() []Result` - 等待并收集结果

3. 在 `main` 中使用 WorkerPool

### 提示

- `Start()` 方法中创建 `workerCount` 个 goroutine
- 每个 worker 从 `tasks` channel 读取任务
- 处理完后发送结果到 `results` channel
- `Wait()` 需要等待 `wg.Wait()` 后关闭 `results`

### 学习目标

- 掌握 Worker Pool 模式
- 理解并发任务的完整生命周期
- 掌握结果收集和汇总

---

## 提交说明

请将完成的练习代码提交到对应目录：

- 练习 1: `exercise/exec_01/main.go`
- 练习 2: `exercise/exec_02/main.go`
- 练习 3: `exercise/exec_03/main.go`

确保所有代码可以编译运行：
```bash
cd exercise/exec_01
go run main.go https://example.com
```

---

## 验证方式

### 练习 1 验证

```bash
go run main.go https://example.com https://httpbin.org/status/200
```

应该输出每个 URL 的状态码和响应时间。

### 练习 2 验证

```bash
go run main.go -c 5 https://example.com https://httpbin.org/status/200
```

应该并发爬取，速度比单线程快。

### 练习 3 验证

```bash
go run main.go https://example.com https://httpbin.org/status/200
```

应该输出汇总统计信息。

---

## 扩展方向

完成基础练习后，可以尝试：

1. **重试机制**：对失败的请求进行重试
2. **超时控制**：使用 context 控制超时
3. **进度显示**：显示爬取进度
4. **结果保存**：将结果保存到文件
5. **代理支持**：支持通过代理访问
