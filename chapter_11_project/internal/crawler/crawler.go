package crawler

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/example/crawler/internal/fetcher"
	"github.com/example/crawler/internal/parser"
	"github.com/example/crawler/pkg/utils"
)

// Config 是爬虫的配置
type Config struct {
	Concurrency int           // 并发数
	Timeout    time.Duration // 超时时间
	Verbose    bool         // 是否输出详细信息
}

// Crawler 是网页爬虫
type Crawler struct {
	config  *Config
	fetcher fetcher.Fetcher
	parser  parser.Parser
}

// New 创建新的爬虫
func New(config *Config) *Crawler {
	return &Crawler{
		config:  config,
		fetcher: fetcher.NewHTTPFetcher(config.Timeout),
		parser:  parser.NewDefaultParser(),
	}
}

// Crawl 并发爬取多个 URL
// 返回爬取结果的汇总信息
func (c *Crawler) Crawl(urls []string) *Summary {
	// 验证 URL
	validURLs := c.validateURLs(urls)

	if len(validURLs) == 0 {
		return &Summary{
			Error: fmt.Errorf("没有有效的 URL"),
		}
	}

	// 创建 Worker Pool
	pool := NewWorkerPool(c.config.Concurrency, len(validURLs))
	pool.Start(c.fetcher, c.config.Timeout)

	// 提交任务
	for _, url := range validURLs {
		task := &Task{URL: url}
		if c.config.Verbose {
			fmt.Printf("提交任务: %s\n", url)
		}
		pool.Submit(task)
	}

	// 关闭任务队列
	pool.Close()

	// 等待结果
	results := pool.Wait()

	// 汇总结果
	return c.summarizeResults(results)
}

// validateURLs 验证 URL 列表
func (c *Crawler) validateURLs(urls []string) []string {
	valid := make([]string, 0, len(urls))

	for _, url := range urls {
		normalized := utils.NormalizeURL(url)
		if utils.IsValidURL(normalized) {
			valid = append(valid, normalized)
		} else {
			fmt.Printf("警告: 无效的 URL '%s'\n", url)
		}
	}

	return valid
}

// Summary 是爬取结果的汇总
type Summary struct {
	Total      int           // 总请求数
	Success    int           // 成功数
	Failure    int           // 失败数
	AvgTime    time.Duration // 平均响应时间
	MinTime    time.Duration // 最小响应时间
	MaxTime    time.Duration // 最大响应时间
	Results    []*Result     // 所有结果
	Error      error         // 错误信息
}

// summarizeResults 汇总爬取结果
func (c *Crawler) summarizeResults(results []*Result) *Summary {
	summary := &Summary{
		Total:   len(results),
		Results: results,
	}

	var totalTime time.Duration
	var minTime time.Duration = time.Hour // 初始化为一个大值
	var maxTime time.Duration

	for _, result := range results {
		if result.Error != nil {
			summary.Failure++
			continue
		}

		summary.Success++
		totalTime += result.Duration

		// 更新最小响应时间
		if result.Duration < minTime {
			minTime = result.Duration
		}

		// 更新最大响应时间
		if result.Duration > maxTime {
			maxTime = result.Duration
		}
	}

	// 计算平均值
	if summary.Success > 0 {
		summary.AvgTime = totalTime / time.Duration(summary.Success)
		summary.MinTime = minTime
		summary.MaxTime = maxTime
	}

	return summary
}

// PrintSummary 打印汇总信息
func (s *Summary) PrintSummary(verbose bool) {
	if s.Error != nil {
		fmt.Printf("错误: %v\n", s.Error)
		return
	}

	fmt.Println("\n=== 爬取结果汇总 ===")
	fmt.Printf("总请求数: %d\n", s.Total)
	fmt.Printf("成功: %d\n", s.Success)
	fmt.Printf("失败: %d\n", s.Failure)

	if s.Success > 0 {
		successRate := float64(s.Success) / float64(s.Total) * 100
		fmt.Printf("成功率: %.2f%%\n", successRate)
		fmt.Printf("平均响应时间: %s\n", utils.FormatDuration(s.AvgTime))
		fmt.Printf("最小响应时间: %s\n", utils.FormatDuration(s.MinTime))
		fmt.Printf("最大响应时间: %s\n", utils.FormatDuration(s.MaxTime))
	}

	if verbose {
		fmt.Println("\n=== 详细结果 ===")
		for _, result := range s.Results {
			s.printResult(result)
		}
	}
}

// printResult 打印单个结果
func (s *Summary) printResult(result *Result) {
	if result.Error != nil {
		fmt.Printf("[错误] %s - %v\n", result.URL, result.Error)
		return
	}

	statusSymbol := "✓"
	if result.StatusCode >= 400 {
		statusSymbol = "✗"
	}

	fmt.Printf("[%s] %s [%d %s] (%s)\n",
		statusSymbol,
		result.URL,
		result.StatusCode,
		result.StatusText,
		utils.FormatDuration(result.Duration),
	)
}

// MultiCrawler 是支持多个 fetcher 的爬虫（用于演示）
type MultiCrawler struct {
	fetchers []fetcher.Fetcher
	parser    parser.Parser
	config    *Config
}

// NewMultiCrawler 创建支持多个 fetcher 的爬虫
func NewMultiCrawler(config *Config) *MultiCrawler {
	// 可以配置多个 fetcher，例如：
	// - 主要 fetcher
	// - 备用 fetcher
	return &MultiCrawler{
		fetchers: []fetcher.Fetcher{
			fetcher.NewHTTPFetcher(config.Timeout),
		},
		parser: parser.NewDefaultParser(),
		config: config,
	}
}

// CrawlWithRetry 带重试的爬取
func (c *MultiCrawler) CrawlWithRetry(urls []string, maxRetries int) *Summary {
	var results []*Result
	var mu sync.Mutex

	// 创建 context 用于控制整体超时
	ctx, cancel := context.WithTimeout(context.Background(), c.config.Timeout*time.Duration(len(urls)))
	defer cancel()

	var wg sync.WaitGroup
	semaphore := make(chan struct{}, c.config.Concurrency)

	for _, url := range urls {
		wg.Add(1)
		go func(url string) {
			defer wg.Done()

			// 获取信号量（限制并发）
			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			// 带重试的爬取
			result := c.crawlWithRetry(ctx, url, maxRetries)

			mu.Lock()
			results = append(results, result)
			mu.Unlock()
		}(url)
	}

	wg.Wait()

	return c.summarizeResults(results)
}

// crawlWithRetry 带重试的单次爬取
func (c *MultiCrawler) crawlWithRetry(ctx context.Context, url string, maxRetries int) *Result {
	var lastResult *Result

	for attempt := 0; attempt <= maxRetries; attempt++ {
		// 检查 context 是否取消
		select {
		case <-ctx.Done():
			return &Result{
				URL:   url,
				Error: ctx.Err(),
			}
		default:
		}

		// 使用第一个 fetcher（可以轮询使用多个 fetcher）
		fetchResult, err := c.fetchers[0].Fetch(ctx, url)

		result := &Result{
			URL: url,
		}

		if err != nil {
			lastResult = result
			if attempt < maxRetries {
				time.Sleep(time.Duration(attempt+1) * 100 * time.Millisecond) // 指数退避
				continue
			}
			result.Error = err
			return result
		}

		if fetchResult.Error != nil {
			lastResult = result
			if attempt < maxRetries {
				time.Sleep(time.Duration(attempt+1) * 100 * time.Millisecond)
				continue
			}
			result.Error = fetchResult.Error
			return result
		}

		// 成功
		result.StatusCode = fetchResult.StatusCode
		result.StatusText = getStatusText(fetchResult.StatusCode)
		result.Duration = fetchResult.Duration
		result.Size = fetchResult.Size
		return result
	}

	return lastResult
}

// getStatusText 返回状态码文本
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

// CheckHealth 检查单个 URL 的健康状态
func CheckHealth(url string, timeout time.Duration) bool {
	client := &http.Client{Timeout: timeout}
	resp, err := client.Get(url)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode >= 200 && resp.StatusCode < 300
}
