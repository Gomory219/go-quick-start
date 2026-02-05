// Main package for crawler CLI
//
// cmd/ 目录是 Go 项目标准约定，存放可执行程序的入口
// 每个 cmd 子目录是一个独立的可执行程序
//
// 与 Java 对比：
// Java: src/main/java/com/example/Main.java
// Go:   cmd/appname/main.go
package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/example/crawler/internal/crawler"
	"github.com/example/crawler/pkg/utils"
)

const (
	version = "1.0.0"
)

func main() {
	// 定义命令行参数
	// Go 使用 flag 包处理命令行参数
	// 与 Java 不同：不需要第三方库（如 Apache Commons CLI）
	var (
		concurrency int
		timeout    string
		verbose    bool
		showVersion bool
	)

	// 定义 flag
	flag.IntVar(&concurrency, "c", 5, "并发数")
	flag.IntVar(&concurrency, "concurrency", 5, "并发数")
	flag.StringVar(&timeout, "t", "10s", "超时时间")
	flag.StringVar(&timeout, "timeout", "10s", "超时时间")
	flag.BoolVar(&verbose, "v", false, "详细输出")
	flag.BoolVar(&verbose, "verbose", false, "详细输出")
	flag.BoolVar(&showVersion, "version", false, "显示版本")
	flag.BoolVar(&showVersion, "V", false, "显示版本")

	// 解析参数
	flag.Usage = usage
	flag.Parse()

	// 显示版本
	if showVersion {
		fmt.Printf("Crawler v%s\n", version)
		os.Exit(0)
	}

	// 获取 URL 参数
	urls := flag.Args()

	// 验证参数
	if len(urls) == 0 {
		fmt.Println("错误: 请提供至少一个 URL")
		flag.Usage()
		os.Exit(1)
	}

	// 解析配置
	config := &crawler.Config{
		Concurrency: utils.ParseConcurrency(fmt.Sprintf("%d", concurrency), 5),
		Timeout:    utils.ParseTimeout(timeout, 10*time.Second),
		Verbose:    verbose,
	}

	// 显示配置
	if verbose {
		printConfig(config, urls)
	}

	// 创建爬虫
	c := crawler.New(config)

	// 执行爬取
	fmt.Println("开始爬取...")
	summary := c.Crawl(urls)

	// 打印结果
	summary.PrintSummary(verbose)

	// 设置退出码
	os.Exit(getExitCode(summary))
}

// usage 打印帮助信息
func usage() {
	fmt.Fprintf(flag.CommandLine.Output(), "Usage: %s [options] <url1> <url2> ...\n\n", os.Args[0])
	fmt.Println("选项:")
	flag.PrintDefaults()
	fmt.Println("\n示例:")
	fmt.Println("  crawler https://example.com https://httpbin.org/status/200")
	fmt.Println("  crawler -c 10 https://example.com")
	fmt.Println("  crawler -t 5s https://example.com")
}

// printConfig 打印配置信息
func printConfig(config *crawler.Config, urls []string) {
	fmt.Println("=== 配置 ===")
	fmt.Printf("并发数: %d\n", config.Concurrency)
	fmt.Printf("超时时间: %s\n", utils.FormatDuration(config.Timeout))
	fmt.Printf("详细输出: %v\n", config.Verbose)
	fmt.Printf("URL 数量: %d\n", len(urls))
	fmt.Println()
}

// getExitCode 根据结果返回退出码
func getExitCode(summary *crawler.Summary) int {
	if summary.Error != nil {
		return 1
	}
	if summary.Failure > 0 && summary.Success == 0 {
		return 1
	}
	return 0
}
