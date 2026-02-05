# Chapter 10 练习题

## 练习 1: 实现一个简单的 Reader ⭐

### 题目描述

实现一个自定义的 io.Reader，将读取的字符转换为大写。

### 要求

1. 定义结构体 `UpperCaseReader`：
   - 包含 `src string` - 源字符串
   - 包含 `pos int` - 当前读取位置

2. 实现 `Read(p []byte) (n int, err error)` 方法：
   - 将字符转为大写后写入 p
   - 返回读取的字节数和错误（io.EOF）

3. 在 `main` 中测试：
   - 创建 `UpperCaseReader`
   - 读取并输出内容

### 提示

- 遍历 p 和 src，每次读取一个字符
- 小写字母转大写：`ch - 32` 或使用 `unicode.ToUpper`
- `io.EOF` 在读取完毕时返回

### 学习目标

- 掌握 io.Reader 接口的实现
- 理解 Read 方法的语义

---

## 练习 2: 文件读写练习 ⭐⭐

### 题目描述

实现一个简单的配置文件读写器。

### 要求

1. 创建 `config` 结构体：
   ```go
   type Config struct {
       Name    string
       Port    int
       Debug   bool
   }
   ```

2. 实现 `Save(filename string) error` 方法：
   - 将配置写入 JSON 格式文件

3. 实现 `Load(filename string) (*Config, error)` 方法：
   - 从文件读取 JSON 并解析

4. 在 `main` 中测试读写

### 提示

- 使用 `encoding/json` 包的 `Marshal` 和 `Unmarshal`
- 使用 `os.WriteFile` 和 `os.ReadFile`
- 记得处理错误

### 学习目标

- 掌握文件读写操作
- 掌握 JSON 编解码
- 掌握错误处理

---

## 练习 3: 使用 strings.Builder 处理字符串 ⭐⭐

### 题目描述

使用 strings.Builder 高效构建字符串，对比不同拼接方式的性能。

### 要求

1. 实现三种字符串拼接方式：
   - 使用 + 拼接
   - 使用 strings.Join
   - 使用 strings.Builder

2. 对每种方式拼接 10000 次 "hello"

3. 测量每种方式的耗时

4. 输出结果对比

### 提示

- 使用 `time.Since()` 测量耗时
- Builder 预分配：`builder.Grow(n)`
- 使用 `strings.Repeat` 生成测试字符串

### 学习目标

- 理解 strings.Builder 的高效性
- 掌握性能测试方法

---

## 练习 4: HTTP 客户端练习 ⭐⭐⭐

### 题目描述

实现一个简单的 HTTP 客户端，带重试和超时功能。

### 要求

1. 创建 `HTTPClient` 结构体：
   ```go
   type HTTPClient struct {
       client  *http.Client
       retries int
   }
   ```

2. 实现 `Get(url string) (*http.Response, error)` 方法：
   - 支持重试（最多 retries 次）
   - 使用 context 控制超时

3. 实现 `Post(url string, data interface{}) (*http.Response, error)` 方法：
   - 支持 JSON 数据
   - 同样支持重试

4. 在 `main` 中测试

### 提示

- 使用 `context.WithTimeout` 设置超时
- 只对可重试的错误进行重试（如超时、网络错误）
- 使用 `http.NewRequestWithContext`

### 学习目标

- 掌握 HTTP 客户端的使用
- 掌握 context 在 HTTP 中的应用
- 理解重试机制的实现

---

## 练习 5: 综合 IO 练习（文件+HTTP）⭐⭐⭐

### 题目描述

实现一个文件下载器，支持断点续传和进度显示。

### 要求

1. 创建 `Downloader` 结构体：
   ```go
   type Downloader struct {
       client   *http.Client
       progress chan int
   }
   ```

2. 实现 `Download(url, filename string) error` 方法：
   - 从 URL 下载文件
   - 支持进度显示（通过 channel）
   - 使用 io.Copy 流式下载

3. 实现 `Resume(url, filename string) error` 方法：
   - 检查本地文件大小
   - 使用 Range 请求头续传

4. 在 `main` 中测试

### 提示

- 使用 `io.CopyN` 限制每次复制的大小
- 使用 `Range: bytes=xxx-` 请求头进行续传
- 使用 `os.Stat` 获取文件大小
- 进度可以在单独的 goroutine 中显示

### 学习目标

- 综合运用文件 IO 和 HTTP
- 掌握流式处理
- 理解并发进度的实现

---

## 提交说明

请将完成的练习代码提交到对应目录：

- 练习 1: `exercise/exec_01/main.go`
- 练习 2: `exercise/exec_02/main.go`
- 练习 3: `exercise/exec_03/main.go`
- 练习 4: `exercise/exec_04/main.go`
- 练习 5: `exercise/exec_05/main.go`

确保所有代码可以编译运行：
```bash
cd exercise/exec_01
go run main.go
```
