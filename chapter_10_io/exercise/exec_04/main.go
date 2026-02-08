package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"time"
)

// TODO: HTTP 客户端练习
type HTTPClient struct {
	client  *http.Client
	retries int
	timeout time.Duration
}

func NewHttpClient(retries int, timeout time.Duration) *HTTPClient {
	return &HTTPClient{
		client: &http.Client{
			Timeout: timeout,
		},
		retries: retries,
	}
}

func (hc *HTTPClient) Get(baseUrl string, queryParam map[string]any) (*http.Response, error) {
	u, err := url.Parse(baseUrl)
	if err != nil {
		return nil, err
	}
	params := url.Values{}
	for k, v := range queryParam {
		params.Add(k, fmt.Sprintf("%v", v))
	}
	u.RawQuery = params.Encode()

	req, err := http.NewRequest("GET", u.String(), nil)
	if err != nil {
		return nil, err
	}
	fmt.Println(req.URL.String())
	for i := 0; i < hc.retries; i++ {
		resp, err := hc.client.Do(req)
		if err != nil {
			// 判断是否超时
			if ne, ok := err.(net.Error); ok && ne.Timeout() {
				fmt.Printf("第%v次请求超时\n", i)
			} else {
				return nil, err

			}
			continue
		}
		return resp, nil
	}
	return nil, fmt.Errorf("重试到达最大次数")
}

func (hc *HTTPClient) Post(baseUrl string, reqBody map[string]any) (*http.Response, error) {
	u, err := url.Parse(baseUrl)
	if err != nil {
		return nil, err
	}
	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", u.String(), bytes.NewReader(jsonData))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	for i := 0; i < hc.retries; i++ {
		resp, err := hc.client.Do(req)
		if err != nil {
			// 判断是否超时
			if ne, ok := err.(net.Error); ok && ne.Timeout() {
				fmt.Printf("第%v次请求超时\n", i)
			} else {
				return nil, err

			}
			continue
		}
		return resp, nil
	}
	return nil, fmt.Errorf("重试到达最大次数")
}

func main() {
	fmt.Println("=== HTTP 客户端练习 ===")

	// TODO: 1. 定义 HTTPClient 结构体
	// TODO: 2. 实现 Get 方法（带重试和超时）
	// TODO: 3. 实现 Post 方法（带重试和超时）
	// TODO: 4. 在 main 中测试
	httpClient := NewHttpClient(5, time.Millisecond*500)
	resp, err := httpClient.Get("https://httpbin.org/delay/1", make(map[string]any))
	if err != nil {
	} else {
		content, _ := io.ReadAll(resp.Body)
		fmt.Println(string(content))
	}
	resp, err = httpClient.Post("https://httpbin.org/post", make(map[string]any))
	if err != nil {

	} else {
		content, _ := io.ReadAll(resp.Body)
		fmt.Println(string(content))
	}

}
