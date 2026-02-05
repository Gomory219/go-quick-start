// Package fetcher 提供 HTTP 请求功能
//
// internal/ 目录存放内部包，只能被当前模块的代码导入
// 外部模块无法导入 internal 包，这保护了内部实现细节
package fetcher

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

// Fetcher 定义了 HTTP 请求的接口
// 使用接口使得实现可以替换（例如用于测试的 Mock Fetcher）
type Fetcher interface {
	Fetch(ctx context.Context, url string) (*FetchResult, error)
}

// FetchResult 表示一次 HTTP 请求的结果
type FetchResult struct {
	StatusCode int     // HTTP 状态码
	Duration   time.Duration // 响应时间
	Size       int64   // 响应大小（字节）
	Error      error   // 错误信息
}

// HTTPFetcher 是 Fetcher 接口的默认实现
type HTTPFetcher struct {
	client *http.Client // HTTP 客户端
}

// NewHTTPFetcher 创建新的 HTTPFetcher
func NewHTTPFetcher(timeout time.Duration) *HTTPFetcher {
	return &HTTPFetcher{
		client: &http.Client{
			Timeout: timeout,
			// 可以添加更多配置：
			// Transport: &http.Transport{...}
			// CheckRedirect: func(req *http.Request, via []*http.Request) error {...}
		},
	}
}

// Fetch 执行 HTTP GET 请求并返回结果
// 使用 context 控制超时和取消
func (f *HTTPFetcher) Fetch(ctx context.Context, url string) (*FetchResult, error) {
	start := time.Now()

	// 创建带 context 的请求
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}

	// 发送请求
	resp, err := f.client.Do(req)
	if err != nil {
		// 检查是否是 context 超时
		if ctx.Err() != nil {
			return &FetchResult{
				Error: fmt.Errorf("请求超时"),
			}, nil
		}
		return &FetchResult{
			Error: fmt.Errorf("请求失败: %w", err),
		}, nil
	}
	defer resp.Body.Close()

	// 计算响应时间
	duration := time.Since(start)

	return &FetchResult{
		StatusCode: resp.StatusCode,
		Duration:   duration,
		Size:       resp.ContentLength,
	}, nil
}

// MockFetcher 是用于测试的 Mock Fetcher
// 在测试中使用可以避免真实的网络请求
type MockFetcher struct {
	Results map[string]*FetchResult
}

// NewMockFetcher 创建 Mock Fetcher
func NewMockFetcher() *MockFetcher {
	return &MockFetcher{
		Results: make(map[string]*FetchResult),
	}
}

// Fetch 返回预设的结果
func (m *MockFetcher) Fetch(ctx context.Context, url string) (*FetchResult, error) {
	// 模拟网络延迟
	time.Sleep(10 * time.Millisecond)

	if result, ok := m.Results[url]; ok {
		return result, nil
	}

	// 返回默认结果
	return &FetchResult{
		StatusCode: 200,
		Duration:   10 * time.Millisecond,
	}, nil
}
