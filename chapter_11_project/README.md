# Chapter 11 - 综合实战项目：网页爬虫

## 📚 学习目标

通过本章实战项目，你将能够：

1. 综合运用前 10 章的知识
2. 理解 Go 项目的标准工程化实践
3. 掌握 cmd、internal、pkg 目录的作用
4. 理解并发处理在实际项目中的应用
5. 具备独立开发 Go CLI 工具的能力

---

## 🎯 项目概述

本项目是一个简单的**并发网页爬虫 CLI 工具**，用于并发抓取多个 URL 的状态码和响应时间。

### 功能特性

- ⚡ 并发爬取多个网页
- 📊 显示每个 URL 的状态码和响应时间
- ⚙️ 支持并发数配置
- ⏱️ 支持超时设置
- 📈 统计成功率和平均响应时间

---

## 📁 项目结构

```
chapter_11_project/
├── README.md                 # 项目说明文档
├── design.md                 # 详细设计文档
├── go.mod                   # Go 模块文件
├── cmd/
│   └── crawler/
│       └── main.go          # CLI 入口
├── internal/
│   ├── crawler/
│   │   ├── crawler.go       # 爬虫核心逻辑
│   │   └── pool.go         # Worker Pool
│   ├── fetcher/
│   │   └── fetcher.go      # HTTP 请求封装
│   └── parser/
│       └── parser.go       # 响应解析
└── pkg/
    └── utils/
        └── utils.go        # 工具函数
```

### 目录说明

| 目录 | 用途 | Java 对比 |
|------|------|-----------|
| `cmd/` | 可执行入口文件 | `src/main/java/` |
| `internal/` | 内部包，外部无法导入 | `internal/` 包（私有） |
| `pkg/` | 可被外部导入的公共包 | `lib/` 或 `utils/` |
| `internal/crawler/` | 爬虫核心逻辑 | `service/` |
| `internal/fetcher/` | HTTP 请求 | `client/` |
| `internal/parser/` | 响应解析 | `parser/` |

---

## 🚀 快速开始

### 编译并运行

```bash
cd chapter_11_project

# 编译
go build -o crawler.exe ./cmd/crawler

# 运行
./crawler.exe https://example.com https://httpbin.org/status/200
```

### 命令行参数

```bash
./crawler.exe [options] <url1> <url2> ...

选项:
  -c, --concurrency int   并发数 (默认 5)
  -t, --timeout duration  超时时间 (默认 10s)
  -v, --verbose          详细输出
```

### 示例

```bash
# 基本用法
./crawler.exe https://example.com https://httpbin.org/status/200

# 指定并发数
./crawler.exe -c 10 https://example.com https://httpbin.org/status/200

# 指定超时
./crawler.exe -t 5s https://example.com https://httpbin.org/delay/1

# 详细输出
./crawler.exe -v https://example.com https://httpbin.org/status/200
```

---

## 🎯 核心概念

### 1. 项目分层设计

```
CLI 层 (cmd/crawler)
    ↓
Crawler 层 (internal/crawler) - 业务逻辑
    ↓
Fetcher 层 (internal/fetcher) - HTTP 请求
    ↓
Parser 层 (internal/parser) - 解析响应
```

### 2. 并发模型

使用 **Worker Pool** 模式：
- 固定数量的 worker goroutine
- 任务通过 channel 分发
- 结果通过 channel 收集

### 3. 错误处理

- 统一的错误类型定义
- 上下文信息传递
- 优雅的错误传播

---

## 📝 练习题

请前往 `exercise/` 目录完成练习：

- ⭐ **练习 1**：实现单线程爬虫
- ⭐⭐ **练习 2**：添加 goroutine 并发支持
- ⭐⭐⭐ **练习 3**：添加 channel 通信和结果收集

---

## 📚 关键技术点

### cmd/ 目录

存放可执行程序的入口文件，每个子目录是一个独立的可执行程序。

### internal/ 目录

存放内部包，这些包只能被当前模块的代码导入。用于保护内部实现细节。

### pkg/ 目录

存放可以被外部导入的公共包。通常是一些通用的工具函数。

### Context 的使用

用于控制请求超时和取消操作。

### 并发控制

使用 WaitGroup 和 channel 控制并发流程。

---

## 🎉 项目总结

通过本项目的学习，你应该已经掌握了：

- ✅ Go 语言的核心语法和特性
- ✅ Go 的并发编程模型（goroutine、channel、sync）
- ✅ Go 项目的工程化实践（cmd、internal、pkg）
- ✅ HTTP 客户端的使用
- ✅ Context 的应用
- ✅ 错误处理和日志
- ✅ 使用 Go 开发 CLI 工具的能力

---

## 🚀 扩展方向

完成基础项目后，可以尝试以下扩展：

1. **持久化存储**：将爬取结果保存到文件或数据库
2. **重试机制**：对失败的请求进行重试
3. **代理支持**：支持通过代理服务器访问
4. **限速控制**：实现请求速率限制
5. **深度爬取**：从页面中提取 URL 继续爬取
6. **HTML 解析**：使用 `golang.org/x/net/html` 解析页面

---

## 📖 参考资源

- [Go 官方文档](https://golang.org/doc/)
- [Go 标准库](https://golang.org/pkg/)
- [Go by Example](https://gobyexample.com/)
- [Effective Go](https://golang.org/doc/effective_go.html)
