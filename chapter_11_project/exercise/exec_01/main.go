package main

import (
	"flag"
	"fmt"
	"net/http"
	"time"
)

// TODO: 实现单线程爬虫

// CrawlResult 表示爬取结果
type CrawlResult struct {
	URL        string
	StatusCode int
	Duration   time.Duration
	Error      error
}

// SimpleCrawler 单线程爬虫
type SimpleCrawler struct {
	client *http.Client
}

func main() {
	fmt.Println("=== 单线程爬虫练习 ===\n")

	// 解析命令行参数
	flag.Parse()
	urls := flag.Args()

	if len(urls) == 0 {
		fmt.Println("请提供 URL")
		return
	}

	// TODO: 1. 创建 SimpleCrawler
	// TODO: 2. 实现 Fetch 方法
	// TODO: 3. 依次爬取 URL 并输出结果

	fmt.Println("请完成练习：实现单线程爬虫")
}

// Fetch 爬取单个 URL（待实现）
func (c *SimpleCrawler) Fetch(url string) *CrawlResult {
	// TODO: 实现 HTTP 请求
	return &CrawlResult{}
}
