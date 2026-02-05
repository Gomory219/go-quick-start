// Package parser 提供响应解析功能
//
// 在这个简单的爬虫项目中，parser 的职责相对简单
// 主要处理 HTTP 响应的元数据
package parser

import (
	"fmt"
	"net/http"
)

// Parser 定义了解析响应的接口
type Parser interface {
	Parse(resp *http.Response) (*ParseResult, error)
}

// ParseResult 表示解析后的结果
type ParseResult struct {
	StatusCode int     // HTTP 状态码
	StatusText string  // 状态码文本
	Success    bool    // 是否成功
	Size       int64   // 响应大小
	Headers    map[string]string // 响应头（部分）
}

// DefaultParser 是 Parser 的默认实现
type DefaultParser struct {
}

// NewDefaultParser 创建新的 DefaultParser
func NewDefaultParser() *DefaultParser {
	return &DefaultParser{}
}

// Parse 解析 HTTP 响应
// 提取状态码、大小等基本信息
func (p *DefaultParser) Parse(resp *http.Response) (*ParseResult, error) {
	if resp == nil {
		return nil, fmt.Errorf("响应为空")
	}

	result := &ParseResult{
		StatusCode: resp.StatusCode,
		StatusText: getStatusText(resp.StatusCode),
		Success:    isSuccess(resp.StatusCode),
		Size:       resp.ContentLength,
	}

	// 提取部分响应头
	result.Headers = make(map[string]string)
	result.Headers["Content-Type"] = resp.Header.Get("Content-Type")
	result.Headers["Server"] = resp.Header.Get("Server")

	return result, nil
}

// getStatusText 返回状态码的文本描述
func getStatusText(code int) string {
	switch {
	case code >= 200 && code < 300:
		return "OK"
	case code >= 300 && code < 400:
		return "Redirect"
	case code == 400:
		return "Bad Request"
	case code == 401:
		return "Unauthorized"
	case code == 403:
		return "Forbidden"
	case code == 404:
		return "Not Found"
	case code == 408:
		return "Request Timeout"
	case code == 429:
		return "Too Many Requests"
	case code == 500:
		return "Internal Server Error"
	case code == 502:
		return "Bad Gateway"
	case code == 503:
		return "Service Unavailable"
	case code == 504:
		return "Gateway Timeout"
	default:
		return fmt.Sprintf("HTTP %d", code)
	}
}

// isSuccess 判断状态码是否表示成功
func isSuccess(code int) bool {
	return code >= 200 && code < 300
}
