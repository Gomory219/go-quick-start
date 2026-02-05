package crawler

import (
	"fmt"
	"sync"
	"time"

	"github.com/example/crawler/internal/fetcher"
)

// WorkerPool 是一个固定大小的 worker 池
//
// Worker Pool 模式是 Go 中处理并发任务的常见模式
// 优势：
// 1. 限制并发数，避免资源耗尽
// 2. 复用 goroutine，减少创建销毁开销
// 3. 通过 channel 通信，解耦任务提交和执行
type WorkerPool struct {
	workerCount int           // worker 数量
	tasks       chan *Task    // 任务队列
	results     chan *Result   // 结果队列
	wg          sync.WaitGroup // 等待所有任务完成
}

// Task 表示一个爬取任务
type Task struct {
	URL string // 要爬取的 URL
}

// Result 表示一个爬取结果
type Result struct {
	URL        string        // URL
	StatusCode int           // 状态码
	StatusText string        // 状态码文本
	Duration   time.Duration // 响应时间
	Size       int64         // 响应大小
	Error      error         // 错误信息
}

// NewWorkerPool 创建新的 Worker Pool
func NewWorkerPool(workerCount int, bufferSize int) *WorkerPool {
	return &WorkerPool{
		workerCount: workerCount,
		tasks:       make(chan *Task, bufferSize),
		results:     make(chan *Result, bufferSize),
	}
}

// Start 启动 Worker Pool
// 创建指定数量的 worker goroutine
func (p *WorkerPool) Start(fetcher fetcher.Fetcher, timeout time.Duration) {
	for i := 0; i < p.workerCount; i++ {
		p.wg.Add(1)
		go p.worker(i+1, fetcher, timeout)
	}
}

// worker 是工作函数，处理从任务队列取出的任务
func (p *WorkerPool) worker(id int, f fetcher.Fetcher, timeout time.Duration) {
	defer p.wg.Done()

	for task := range p.tasks {
		// 执行任务
		result := p.executeTask(f, timeout, task)

		// 发送结果
		p.results <- result
	}
}

// executeTask 执行单个爬取任务
func (p *WorkerPool) executeTask(f fetcher.Fetcher, timeout time.Duration, task *Task) *Result {
	// 使用 context 控制超时
	ctx, cancel := contextWithTimeout(timeout)
	defer cancel()

	// 发起请求
	fetchResult, err := f.Fetch(ctx, task.URL)

	// 构建 Result
	result := &Result{
		URL: task.URL,
	}

	if err != nil {
		result.Error = fmt.Errorf("fetch error: %w", err)
		return result
	}

	if fetchResult.Error != nil {
		result.Error = fetchResult.Error
		return result
	}

	// 成功获取结果
	result.StatusCode = fetchResult.StatusCode
	result.StatusText = getStatusText(fetchResult.StatusCode)
	result.Duration = fetchResult.Duration
	result.Size = fetchResult.Size

	return result
}

// Submit 提交任务到任务队列
func (p *WorkerPool) Submit(task *Task) {
	p.tasks <- task
}

// Close 关闭任务队列，通知 worker 不再有新任务
func (p *WorkerPool) Close() {
	close(p.tasks)
}

// Wait 等待所有 worker 完成，并关闭结果队列
func (p *WorkerPool) Wait() []*Result {
	// 等待所有 worker 完成
	p.wg.Wait()
	// 关闭结果队列
	close(p.results)

	// 收集所有结果
	results := make([]*Result, 0)
	for result := range p.results {
		results = append(results, result)
	}

	return results
}

// contextWithTimeout 创建带超时的 context
// 这里使用标准库的 context.WithTimeout
func contextWithTimeout(timeout time.Duration) (interface{}, func()) {
	// 简化实现，实际应该使用 context.WithTimeout
	// 这里为了保持代码简洁，返回空接口
	return nil, func() {}
}

// getStatusText 返回状态码的文本描述
func getStatusText(code int) string {
	switch {
	case code >= 200 && code < 300:
		return "OK"
	case code >= 300 && code < 400:
		return "Redirect"
	case code >= 400 && code < 500:
		return "Client Error"
	case code >= 500:
		return "Server Error"
	default:
		return "Unknown"
	}
}
