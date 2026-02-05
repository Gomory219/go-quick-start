# Chapter 10 - IO 模型与标准库

## 📚 学习目标

- 理解 `io.Reader` 和 `io.Writer` 接口的设计思想
- 掌握文件 IO 操作
- 掌握内存 IO（`bytes.Buffer`、`strings.Builder`）
- 掌握 HTTP 客户端和服务端
- 理解 `context` 在 IO 操作中的作用

---

## 🎯 核心概念

### 1. io.Reader / io.Writer 接口

Go 的 IO 系统基于两个核心接口，这是 Go 接口设计的经典案例。

#### 1.1 io.Reader 接口

```go
type Reader interface {
    Read(p []byte) (n int, err error)
}
```

**使用规则：**
- `Read` 方法最多读取 `len(p)` 字节
- 返回 `n` 表示实际读取的字节数
- 返回 `io.EOF` 表示没有更多数据可读
- `n` 可能为 0（即使没有错误）

#### 1.2 io.Writer 接口

```go
type Writer interface {
    Write(p []byte) (n int, err error)
}
```

**使用规则：**
- `Write` 方法写入 `len(p)` 字节
- 返回 `n` 表示实际写入的字节数
- 返回 `err` 表示写入错误

#### 1.3 常见实现

| 类型 | 实现 Reader | 实现 Writer |
|------|------------|------------|
| `*os.File` | ✅ | ✅ |
| `net.Conn` | ✅ | ✅ |
| `bytes.Buffer` | ✅ | ✅ |
| `strings.Reader` | ✅ | ❌ |
| `bufio.Reader` | ✅ | ❌ |
| `bufio.Writer` | ❌ | ✅ |

#### 1.4 io 包的辅助函数

```go
// 读取所有数据直到 EOF
data, err := io.ReadAll(reader)

// 从 reader 复制到 writer
n, err := io.Copy(writer, reader)

// 复制带缓冲限制（限制读取量）
n, err := io.CopyN(writer, reader, 1024)

// 读取至少 min 字节
n, err := io.ReadAtLeast(reader, buf, min)

// 读取刚好 len(buf) 字节
n, err := io.ReadFull(reader, buf)
```

---

### 2. 文件 IO

Go 使用 `os` 包进行文件操作。

#### 2.1 读取文件

```go
// 方式 1：读取全部内容
content, err := os.ReadFile("file.txt")

// 方式 2：打开文件后读取
file, err := os.Open("file.txt")
if err != nil {
    return err
}
defer file.Close()

data := make([]byte, 1024)
n, err := file.Read(data)

// 方式 3：使用缓冲读取器
buf := bufio.NewReader(file)
line, err := buf.ReadString('\n')
```

#### 2.2 写入文件

```go
// 方式 1：写入全部内容
err := os.WriteFile("file.txt", []byte("hello"), 0644)

// 方式 2：打开文件后写入
file, err := os.Create("file.txt")
if err != nil {
    return err
}
defer file.Close()

_, err = file.Write([]byte("hello"))

// 方式 3：追加写入
file, err := os.OpenFile("file.txt", os.O_APPEND|os.O_WRONLY, 0644)
defer file.Close()
_, err = file.Write([]byte("appended"))
```

#### 2.3 文件权限

```go
// 八进制表示权限
0644 // rw-r--r-- (所有者读写，组和其他只读)
0755 // rwxr-xr-x (所有者读写执行，组和其他读执行)
```

---

### 3. 内存 IO

Go 提供了高效的内存 IO 工具。

#### 3.1 bytes.Buffer

```go
// 创建 Buffer
var buf bytes.Buffer
buf := bytes.NewBuffer([]byte("hello"))

// 写入
buf.WriteString(" ")
buf.WriteByte('G')
buf.Write([]byte("o!"))

// 读取
data := buf.Bytes()
str := buf.String()

// 重置
buf.Reset()
```

#### 3.2 strings.Builder

```go
// 创建 Builder
var builder strings.Builder

// 写入（比 strings.Join 或 + 拼接更高效）
builder.WriteString("Hello")
builder.WriteString(" ")
builder.WriteString("Go!")

// 获取结果
str := builder.String()

// 增长容量（预分配）
builder.Grow(100)
```

**bytes.Buffer vs strings.Builder：**
- `bytes.Buffer`：存储 `[]byte`，可读可写
- `strings.Builder`：专注于构建字符串，写入更高效

---

### 4. HTTP IO

Go 标准库提供了完整的 HTTP 支持。

#### 4.1 HTTP 客户端

```go
// 简单 GET 请求
resp, err := http.Get("https://example.com")
if err != nil {
    return err
}
defer resp.Body.Close()

body, err := io.ReadAll(resp.Body)

// 创建自定义客户端
client := &http.Client{
    Timeout: 30 * time.Second,
}

// POST 请求
resp, err := client.Post(
    "https://example.com/api",
    "application/json",
    bytes.NewBuffer(data),
)

// 自定义请求
req, err := http.NewRequest("GET", "https://example.com", nil)
req.Header.Set("Authorization", "Bearer token")
resp, err := client.Do(req)
```

#### 4.2 HTTP 服务端

```go
// 简单服务器
http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
    w.Write([]byte("Hello, Go!"))
})
http.ListenAndServe(":8080", nil)

// 使用 http.Server
srv := &http.Server{
    Addr:    ":8080",
    Handler: mux,
}

srv.ListenAndServe()
```

#### 4.3 响应处理

```go
// 获取状态码
status := resp.StatusCode

// 获取响应头
contentType := resp.Header.Get("Content-Type")

// 流式读取（大文件）
file, _ := os.Create("download.zip")
defer file.Close()
io.Copy(file, resp.Body)
```

---

### 5. Context

Context 用于控制请求的生命周期，支持取消和超时。

#### 5.1 创建 Context

```go
// 根 context（永不取消）
ctx := context.Background()

// 可取消的 context
ctx, cancel := context.WithCancel(context.Background())

// 超时 context
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

// 定时器 context
ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(time.Hour))
```

#### 5.2 使用 Context

```go
// 在 HTTP 请求中
ctx := r.Context()

// 带超时的 HTTP 请求
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

req, _ := http.NewRequestWithContext(ctx, "GET", url, nil)
resp, err := client.Do(req)
```

#### 5.3 检查取消

```go
select {
case <-ctx.Done():
    // context 被取消或超时
    err := ctx.Err()
    if errors.Is(err, context.Canceled) {
        // 被取消
    } else if errors.Is(err, context.DeadlineExceeded) {
        // 超时
    }
default:
    // 继续
}
```

---

## 🆚 与 Java 对比

### IO 接口

| Java | Go |
|------|-----|
| `InputStream` / `OutputStream` | `io.Reader` / `io.Writer` |
| `Reader` / `Writer` | `io.Reader` / `io.Writer`（统一） |
| `read(byte[])` | `Read([]byte)` |
| `write(byte[])` | `Write([]byte)` |

### 文件操作

| Java | Go |
|------|-----|
| `FileInputStream` / `FileOutputStream` | `*os.File`（实现 Reader/Writer） |
| `BufferedReader` | `bufio.Reader` |
| `BufferedWriter` | `bufio.Writer` |
| `Files.readAllLines()` | `os.ReadFile()` / `bufio.Scanner` |

### HTTP

| Java | Go |
|------|-----|
| `HttpClient` | `http.Client` |
| `HttpRequest` | `http.Request` |
| `HttpResponse` | `http.Response` |
| `Spring WebClient` | 标准库 `http` |

### Context

| Java | Go |
|------|-----|
| `Future.cancel()` | `context.WithCancel()` |
| `CompletableFuture.orTimeout()` | `context.WithTimeout()` |
| `@Transactional(timeout=5)` | `context.WithDeadline()` |

---

## ⚠️ 易踩坑说明

### 坑 1：忘记关闭资源

```go
// ❌ 错误：忘记关闭文件
file, _ := os.Open("file.txt")
data := make([]byte, 100)
file.Read(data)
// 文件描述符泄漏

// ✅ 正确：使用 defer 关闭
file, _ := os.Open("file.txt")
defer file.Close()
data := make([]byte, 100)
file.Read(data)
```

### 坑 2：忽略 EOF 错误

```go
// ❌ 错误：把 EOF 当作错误处理
n, err := reader.Read(buf)
if err != nil {
    return err  // 会把 EOF 当作错误返回
}

// ✅ 正确：检查是否为 EOF
n, err := reader.Read(buf)
if err != nil && err != io.EOF {
    return err
}
```

### 坑 3：Context 取消后没有释放

```go
// ❌ 错误：忘记调用 cancel()
ctx, _ := context.WithTimeout(context.Background(), time.Second)
// 资源泄漏

// ✅ 正确：使用 defer 释放
ctx, cancel := context.WithTimeout(context.Background(), time.Second)
defer cancel()
```

### 坑 4：strings.Builder 混用 WriteString 和 Write

```go
// ⚠️ 注意：Builder 只接受 string 或 []byte
var b strings.Builder
b.WriteString("hello")  // ✅
b.Write([]byte("world")) // ✅
// b.WriteByte('x')  // ❌ Builder 没有 ByteWriter 方法
```

### 坑 5：HTTP 响应体未关闭

```go
// ❌ 错误：响应体未关闭
resp, _ := http.Get(url)
body, _ := io.ReadAll(resp.Body)
// 连接不会复用

// ✅ 正确：总是关闭响应体
resp, _ := http.Get(url)
defer resp.Body.Close()
body, _ := io.ReadAll(resp.Body)
```

---

## 🔍 Java 工程师常见误区

### 误区 1：认为需要显式关闭所有 Reader

**错误理解：** 像在 Java 中一样，所有 Reader/Writer 都需要关闭

**正确理解：** Go 中只有 `*os.File`、网络连接等需要关闭
- `bytes.Buffer`：不需要关闭（内存中）
- `strings.Reader`：不需要关闭
- `bufio.Reader`：不需要关闭，但底层 Reader 需要关闭

### 误区 2：使用 + 拼接字符串

**错误理解：** `str = str + "text"` 性能还可以

**正确理解：** 使用 `strings.Builder` 更高效
- Go 的字符串拼接会创建新字符串
- `strings.Builder` 内部使用 `[]byte`，避免重复分配

### 误区 3：忽略 Context 的传递

**错误理解：** Context 只用于 HTTP 请求

**正确理解：** Context 应该贯穿整个调用链
- 数据库查询
- 外部 API 调用
- 长时间运行的任务

### 误区 4：错误处理 EOF

**错误理解：** `io.EOF` 是一个错误

**正确理解：** `io.EOF` 是正常的结束信号
- 表示没有更多数据可读
- 应该与真正的错误区分处理

---

## 📝 练习题

请前往 `exercise/` 目录完成练习：

- ⭐ **练习 1**：实现一个简单的 Reader
- ⭐⭐ **练习 2**：文件读写练习
- ⭐⭐ **练习 3**：使用 bytes.Buffer 处理字符串
- ⭐⭐⭐ **练习 4**：HTTP 客户端练习
- ⭐⭐⭐ **练习 5**：综合 IO 练习（文件+HTTP）

---

## 🚀 下一步

完成本章学习后，继续学习：

- **Chapter 11**：综合实战项目
