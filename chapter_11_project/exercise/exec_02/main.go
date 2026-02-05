package main

import (
	"flag"
	"fmt"
	"net/http"
	"sync"
	"time"
)

// TODO: 添加 goroutine 并发支持

// CrawlResult 表示爬取结果
type CrawlResult struct {
	URL        string
	StatusCode int
	Duration   time.Duration
	Error      error
}

// ConcurrentCrawler 并发爬虫
type ConcurrentCrawler struct {
	client      *http.Client
	concurrency int
}

func main() {
	fmt.Println("=== 并发爬虫练习 ===\n")

	// 解析命令行参数
	var concurrency int
	flag.IntVar(&concurrency, "c", 5, "并发数")
	flag.Parse()
	urls := flag.Args()

	if len(urls) == 0 {
		fmt.Println("请提供 URL")
		return
	}

	// TODO: 1. 创建 ConcurrentCrawler
	// TODO: 2. 实现 CrawlConcurrent 方法
	// TODO: 3. 使用 goroutine 并发爬取

	fmt.Println("请完成练习：实现并发爬虫")
}

// CrawlConcurrent 并发爬取多个 URL（待实现）
func (c *ConcurrentCrawler) CrawlConcurrent(urls []string) []*CrawlResult {
	// TODO: 实现 Worker Pool 或并发模式
	return nil
}

// Fetch 爬取单个 URL
func (c *ConcurrentCrawler) Fetch(url string) *CrawlResult {
	start := time.Now()
	resp, err := c.client.Get(url)
	duration := time.Since(start)

	result := &CrawlResult{
		URL:      url,
		Duration: duration,
	}

	if err != nil {
		result.Error = err
		return result
	}
	defer resp.Body.Close()

	result.StatusCode = resp.StatusCode
	return result
}
