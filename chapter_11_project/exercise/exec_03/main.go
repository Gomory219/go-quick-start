package main

import (
	"flag"
	"fmt"
	"net/http"
	"sync"
	"time"
)

// TODO: 完整的 Worker Pool 实现

// Task 表示一个爬取任务
type Task struct {
	URL string
}

// Result 表示爬取结果
type Result struct {
	URL        string
	StatusCode int
	Duration   time.Duration
	Error      error
}

// WorkerPool 是完整的 Worker Pool 实现
type WorkerPool struct {
	workerCount int
	tasks       chan Task
	results     chan Result
	wg          sync.WaitGroup
}

func main() {
	fmt.Println("=== Worker Pool 练习 ===\n")

	// 解析命令行参数
	var concurrency int
	flag.IntVar(&concurrency, "c", 5, "并发数")
	flag.Parse()
	urls := flag.Args()

	if len(urls) == 0 {
		fmt.Println("请提供 URL")
		return
	}

	// TODO: 1. 实现 WorkerPool 方法
	// TODO: 2. 在 main 中使用 WorkerPool

	fmt.Println("请完成练习：实现完整的 Worker Pool")
}

// NewWorkerPool 创建 Worker Pool
func NewWorkerPool(workerCount int, bufferSize int) *WorkerPool {
	return &WorkerPool{
		workerCount: workerCount,
		tasks:       make(chan Task, bufferSize),
		results:     make(chan Result, bufferSize),
	}
}

// Start 启动 Worker Pool（待实现）
func (p *WorkerPool) Start() {
	// TODO: 启动 worker goroutine
}

// worker 工作函数（待实现）
func (p *WorkerPool) worker(id int) {
	// TODO: 从 tasks channel 读取任务
	// TODO: 执行任务并发送结果到 results channel
}

// Submit 提交任务（待实现）
func (p *WorkerPool) Submit(task Task) {
	// TODO: 发送任务到 tasks channel
}

// Close 关闭任务队列
func (p *WorkerPool) Close() {
	close(p.tasks)
}

// Wait 等待所有任务完成并收集结果（待实现）
func (p *WorkerPool) Wait() []Result {
	// TODO: 等待 wg.Wait()
	// TODO: 关闭 results channel
	// TODO: 收集并返回结果
	return nil
}
