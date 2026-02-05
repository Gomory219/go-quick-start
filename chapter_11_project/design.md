# 网页爬虫项目设计文档

## 1. 项目概述

### 1.1 目标

实现一个并发网页爬虫 CLI 工具，用于并发抓取多个 URL 并统计结果。

### 1.2 功能需求

- 并发抓取多个 URL
- 显示每个 URL 的状态码和响应时间
- 支持并发数配置
- 支持超时设置
- 统计成功率和平均响应时间

### 1.3 非功能需求

- 高性能：使用并发加速抓取
- 可配置：通过命令行参数调整行为
- 健壮性：良好的错误处理
- 可扩展：模块化设计便于扩展

---

## 2. 架构设计

### 2.1 分层架构

```
┌─────────────────────────────────────┐
│         CLI 层 (cmd/crawler)       │  命令行参数解析
└────────────────┬────────────────────┘
                 │
┌────────────────▼────────────────────┐
│      Crawler 层 (internal)         │  业务逻辑
├────────────────────────────────────┤
│  • crawler.go - 核心逻辑          │
│  • pool.go - Worker Pool          │
└────────────────┬────────────────────┘
                 │
    ┌────────────┴────────────┐
    │                         │
┌───▼─────────┐      ┌──────▼───────┐
│  Fetcher    │      │   Parser     │
│ (HTTP 请求) │      │  (响应解析)  │
└─────────────┘      └──────────────┘
```

### 2.2 数据流

```
URLs 输入
    │
    ▼
[任务队列] ← Worker Pool
    │
    ▼
[并发处理]
    │
    ├─→ Fetcher → HTTP 请求
    │
    └─→ Parser → 解析结果
        │
        ▼
[结果收集]
    │
    ▼
统计输出
```

---

## 3. 模块设计

### 3.1 cmd/crawler/main.go

**职责：** CLI 入口，参数解析

**功能：**
- 解析命令行参数
- 创建配置
- 调用 crawler 执行
- 输出结果

### 3.2 internal/crawler

#### crawler.go

**职责：** 爬虫核心逻辑

**结构体：**
```go
type Crawler struct {
    fetcher   Fetcher
    parser    Parser
    config    *Config
}

type Config struct {
    Concurrency int
    Timeout    time.Duration
    Verbose    bool
}
```

**方法：**
- `New(config *Config) *Crawler` - 创建爬虫
- `Crawl(urls []string) (*Result, error)` - 爬取多个 URL

#### pool.go

**职责：** Worker Pool 实现

**结构体：**
```go
type WorkerPool struct {
    workerCount int
    tasks       chan *Task
    results     chan *Result
    wg          sync.WaitGroup
}

type Task struct {
    URL string
}

type Result struct {
    URL         string
    StatusCode  int
    Duration    time.Duration
    Error       error
}
```

**方法：**
- `NewWorkerPool(count int) *WorkerPool` - 创建 Worker Pool
- `Start()` - 启动 worker
- `Submit(task *Task)` - 提交任务
- `Wait() []*Result` - 等待所有任务完成

### 3.3 internal/fetcher

**职责：** HTTP 请求封装

**接口：**
```go
type Fetcher interface {
    Fetch(ctx context.Context, url string) (*http.Response, error)
}
```

**实现：**
```go
type HTTPFetcher struct {
    client *http.Client
}
```

### 3.4 internal/parser

**职责：** 响应解析

**接口：**
```go
type Parser interface {
    Parse(resp *http.Response) (*ParsedResult, error)
}

type ParsedResult struct {
    StatusCode int
    Duration  time.Duration
}
```

### 3.5 pkg/utils

**职责：** 工具函数

**函数：**
- `ParseDuration(s string) (time.Duration, error)`
- `IsValidURL(s string) bool`
- `FormatDuration(d time.Duration) string`

---

## 4. 并发模型

### 4.1 Worker Pool

```
     Tasks Channel
          │
    ┌─────┴─────┬─────────┬─────────┐
    │           │         │         │
 Worker 1   Worker 2  Worker 3  Worker N
    │           │         │         │
    └─────┬─────┴─────────┴─────────┘
          │
     Results Channel
```

### 4.2 流程

1. 主 goroutine 创建 Worker Pool
2. 将所有 URL 放入任务队列
3. Worker goroutine 从队列取任务并执行
4. 结果发送到结果 channel
5. 主 goroutine 收集结果并输出

---

## 5. 错误处理

### 5.1 错误类型

```go
type ErrorType int

const (
    ErrInvalidURL ErrorType = iota
    ErrTimeout
    ErrConnectionFailed
    ErrTooManyRedirects
)

type CrawlError struct {
    Type    ErrorType
    URL     string
    Message string
}
```

### 5.2 错误传播

```
Fetcher → Parser → Worker Pool → Crawler → CLI
```

---

## 6. 测试策略

### 6.1 单元测试

- fetcher: 测试 HTTP 请求
- parser: 测试响应解析
- pool: 测试 Worker Pool

### 6.2 集成测试

- 测试完整的爬取流程
- 测试并发行为

### 6.3 Mock

- 使用 httptest 模拟 HTTP 服务器
- 避免依赖外部网络

---

## 7. 扩展点

### 7.1 存储扩展

- 添加文件存储
- 添加数据库存储

### 7.2 功能扩展

- 重试机制
- 代理支持
- 速率限制
- 深度爬取

### 7.3 输出扩展

- JSON 输出
- CSV 输出
- 实时进度条
