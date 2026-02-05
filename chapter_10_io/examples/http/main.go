package main

import (
    "encoding/json"
    "fmt"
    "io"
    "net/http"
    "time"
)

// 演示 HTTP 客户端和服务端
//
// Go 标准库提供了完整的 HTTP 支持
// 与 Java 对比：
// Java: HttpClient, HttpURLConnection, Spring WebClient...
// Go: http 包（标准库），简洁强大
func main() {
    fmt.Println("=== HTTP 演示 ===\n")

    demonstrateSimpleGet()
    demonstrateHttpClient()
    demonstratePostRequest()
    demonstrateRequestHeaders()
    demonstrateQueryParameters()
    demonstrateHandleResponse()
    demonstrateServerErrorHandling()
}

// 演示简单的 GET 请求
func demonstrateSimpleGet() {
    fmt.Println("--- 简单 GET 请求 ---")

    // 使用 http.Get 发送 GET 请求
    // 注意：这里使用 httpbin.org 进行测试
    resp, err := http.Get("https://httpbin.org/get")
    if err != nil {
        fmt.Printf("请求失败: %v\n", err)
        return
    }
    defer resp.Body.Close() // 重要：关闭响应体

    fmt.Printf("状态码: %d\n", resp.StatusCode)
    fmt.Printf("协议: %s\n", resp.Proto)

    // 读取响应体
    body, err := io.ReadAll(resp.Body)
    if err != nil {
        fmt.Printf("读取响应体失败: %v\n", err)
        return
    }

    fmt.Printf("响应体 (部分): %s\n", string(body[:min(len(body), 200)]))

    fmt.Println()
}

// 演示使用 http.Client
func demonstrateHttpClient() {
    fmt.Println("--- 自定义 http.Client ---")

    // 创建自定义 Client，可以配置超时等
    client := &http.Client{
        Timeout: 10 * time.Second, // 请求超时时间
    }

    // 使用 Client 发送请求
    resp, err := client.Get("https://httpbin.org/delay/1")
    if err != nil {
        fmt.Printf("请求失败: %v\n", err)
        return
    }
    defer resp.Body.Close()

    fmt.Printf("状态码: %d\n", resp.StatusCode)
    fmt.Printf("响应时间: <= 10s (配置超时)\n")

    fmt.Println()
}

// 演示 POST 请求
func demonstratePostRequest() {
    fmt.Println("--- POST 请求 ---")

    client := &http.Client{
        Timeout: 10 * time.Second,
    }

    // 准备要发送的数据（JSON 格式）
    data := map[string]interface{}{
        "name":  "Go",
        "value": 42,
    }
    jsonData, _ := json.Marshal(data)

    // 使用 Post 方法
    resp, err := client.Post(
        "https://httpbin.org/post",
        "application/json",
        jsonData, // 实现了 io.Reader
    )
    if err != nil {
        fmt.Printf("请求失败: %v\n", err)
        return
    }
    defer resp.Body.Close()

    fmt.Printf("状态码: %d\n", resp.StatusCode)

    // 读取响应
    body, _ := io.ReadAll(resp.Body)
    fmt.Printf("响应体 (部分): %s\n", string(body[:min(len(body), 200)]))

    fmt.Println()
}

// 演示自定义请求头
func demonstrateRequestHeaders() {
    fmt.Println("--- 自定义请求头 ---")

    client := &http.Client{Timeout: 10 * time.Second}

    // 创建 Request 对象
    req, err := http.NewRequest("GET", "https://httpbin.org/headers", nil)
    if err != nil {
        fmt.Printf("创建请求失败: %v\n", err)
        return
    }

    // 设置请求头
    req.Header.Set("Content-Type", "application/json")
    req.Header.Set("Authorization", "Bearer token123")
    req.Header.Set("X-Custom-Header", "CustomValue")
    req.Header.Add("X-Multi-Header", "Value1")
    req.Header.Add("X-Multi-Header", "Value2")

    // 发送请求
    resp, err := client.Do(req)
    if err != nil {
        fmt.Printf("请求失败: %v\n", err)
        return
    }
    defer resp.Body.Close()

    fmt.Printf("状态码: %d\n", resp.StatusCode)

    // 读取响应（httpbin 会返回我们发送的请求头）
    body, _ := io.ReadAll(resp.Body)
    fmt.Printf("响应体 (部分): %s\n", string(body[:min(len(body), 300)]))

    fmt.Println()
}

// 演示查询参数
func demonstrateQueryParameters() {
    fmt.Println("--- 查询参数 ---")

    // 方式 1: 手动拼接 URL
    url1 := "https://httpbin.org/get?name=Go&lang=go"
    resp1, _ := http.Get(url1)
    resp1.Body.Close()
    fmt.Printf("方式 1 URL: %s\n", url1)

    // 方式 2: 使用 http.NewRequest
    client := &http.Client{Timeout: 10 * time.Second}
    req, _ := http.NewRequest("GET", "https://httpbin.org/get", nil)
    req.URL.RawQuery = "name=Go&lang=go" // 设置查询字符串
    resp2, _ := client.Do(req)
    resp2.Body.Close()
    fmt.Printf("方式 2 RawQuery: %s\n", req.URL.String())

    fmt.Println()
}

// 演示处理响应
func demonstrateHandleResponse() {
    fmt.Println("--- 处理响应 ---")

    resp, err := http.Get("https://httpbin.org/get")
    if err != nil {
        return
    }
    defer resp.Body.Close()

    // 获取状态码
    fmt.Printf("状态码: %d\n", resp.StatusCode)
    fmt.Printf("状态: %s\n", resp.Status)

    // 获取响应头
    fmt.Println("响应头:")
    for key, values := range resp.Header {
        for _, value := range values {
            fmt.Printf("  %s: %s\n", key, value)
        }
    }

    // 获取特定头
    contentType := resp.Header.Get("Content-Type")
    fmt.Printf("Content-Type: %s\n", contentType)

    // 读取响应体
    body, _ := io.ReadAll(resp.Body)
    fmt.Printf("响应体大小: %d 字节\n", len(body))

    fmt.Println()
}

// 演示错误处理
func demonstrateServerErrorHandling() {
    fmt.Println("--- 错误处理 ---")

    // 1. DNS 错误
    resp, err := http.Get("https://this-domain-does-not-exist-12345.com")
    if err != nil {
        fmt.Printf("DNS 错误: %v\n", err)
    } else {
        resp.Body.Close()
    }

    // 2. 404 错误
    resp, err = http.Get("https://httpbin.org/status/404")
    if err != nil {
        fmt.Printf("请求错误: %v\n", err)
    } else {
        fmt.Printf("状态码: %d (404 Not Found)\n", resp.StatusCode)
        resp.Body.Close()
    }

    // 3. 超时
    client := &http.Client{Timeout: 100 * time.Millisecond}
    resp, err = client.Get("https://httpbin.org/delay/2")
    if err != nil {
        fmt.Printf("超时错误: %v\n", err)
    } else {
        resp.Body.Close()
    }

    fmt.Println()
}

// 演示 JSON 请求和响应
func demonstrateJsonRequest() {
    fmt.Println("--- JSON 请求和响应 ---")

    client := &http.Client{Timeout: 10 * time.Second}

    // 准备请求数据
    reqData := map[string]interface{}{
        "userId": 1,
        "id":      1,
        "title":   "Test Post",
        "body":    "This is a test post",
    }
    jsonData, _ := json.Marshal(reqData)

    // 发送 POST 请求
    resp, err := client.Post(
        "https://jsonplaceholder.typicode.com/posts",
        "application/json; charset=utf-8",
        jsonData,
    )
    if err != nil {
        fmt.Printf("请求失败: %v\n", err)
        return
    }
    defer resp.Body.Close()

    // 解析响应
    var result map[string]interface{}
    json.NewDecoder(resp.Body).Decode(&result)

    fmt.Printf("响应 ID: %v\n", result["id"])
    fmt.Printf("响应 Title: %v\n", result["title"])

    fmt.Println()
}

// 演示流式下载（大文件）
func demonstrateStreamingDownload() {
    fmt.Println("--- 流式下载 ---")

    client := &http.Client{Timeout: 10 * time.Second}

    // 发送请求
    resp, err := client.Get("https://httpbin.org/stream/5")
    if err != nil {
        fmt.Printf("请求失败: %v\n", err)
        return
    }
    defer resp.Body.Close()

    // 流式读取（一行一行处理）
    decoder := json.NewDecoder(resp.Body)
    count := 0
    for {
        var data map[string]interface{}
        if err := decoder.Decode(&data); err != nil {
            if err == io.EOF {
                break
            }
            fmt.Printf("解码错误: %v\n", err)
            break
        }
        count++
        if count > 3 {
            fmt.Printf("... (共 %d 条数据)\n", count)
            break
        }
        fmt.Printf("收到数据 %d: %v\n", count, data["url"])
    }

    fmt.Println()
}

// 辅助函数：返回较小的值
func min(a, b int) int {
    if a < b {
        return a
    }
    return b
}

// 演示 HTTP 服务端（注释，避免实际启动服务器）
func demonstrateHTTPServer() {
    fmt.Println("--- HTTP 服务端示例 ---")

    fmt.Println("以下代码演示如何启动 HTTP 服务端：")
    fmt.Println()
    fmt.Println(`package main`)
    fmt.Println(`import "net/http"`)
    fmt.Println()
    fmt.Println(`func main() {`)
    fmt.Println(`    // 注册处理函数`)
    fmt.Println(`    http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {`)
    fmt.Println(`        w.Write([]byte("Hello, Go!"))`)
    fmt.Println(`    })`)
    fmt.Println()
    fmt.Println(`    http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {`)
    fmt.Println(`        w.Write([]byte("OK"))`)
    fmt.Println(`    })`)
    fmt.Println()
    fmt.Println(`    // 启动服务器`)
    fmt.Println(`    http.ListenAndServe(":8080", nil)`)
    fmt.Println(`}`)
    fmt.Println()
    fmt.Println("常用路由方式:")
    fmt.Println("  - http.HandleFunc: 函数式路由")
    fmt.Println("  - http.ServeMux: 自定义路由器")
    fmt.Println("  - 第三方框架: Gin, Echo, Chi...")

    fmt.Println()
}
