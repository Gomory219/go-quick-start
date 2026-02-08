package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// TODO: 完成 WaitGroup 练习

func downloadFile(url string) {
	time.Sleep(time.Duration(rand.Intn(1000)) * time.Millisecond)
	fmt.Printf("文件 %s 下载完成\n", url)
}

func main() {
	fmt.Print("=== WaitGroup 等待多个 Goroutine 练习 ===\n")
	// TODO: 1. 创建 downloadFile 函数
	// TODO: 2. 定义 URL 列表
	// TODO: 3. 对每个 URL 启动下载 goroutine
	// TODO: 4. 等待所有下载完成并输出总耗时

	begin := time.Now()

	urls := []string{"url1", "url2", "url3", "url4"}
	var wg sync.WaitGroup

	for _, url := range urls {
		wg.Go(func() {
			downloadFile(url)
		})
	}
	wg.Wait()

	duration := time.Since(begin)
	fmt.Printf("运行耗时：%v", duration)

}
