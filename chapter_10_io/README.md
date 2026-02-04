# 第十章：IO 模型与标准库

## 📚 学习目标

通过本章学习，你将能够：

1. 理解 io.Reader 和 io.Writer 接口
2. 掌握文件 IO 操作
3. 理解 bytes 和 strings 包的使用
4. 掌握 HTTP 中的 IO
5. 理解流式处理思想

---

## 🎯 核心概念

### 1. io.Reader / io.Writer

Go 的 IO 基于接口设计。

```go
type Reader interface {
    Read([]byte) (int, error)
}

type Writer interface {
    Write([]byte) (int, error)
}
```

### 2. 文件 IO

```go
file, err := os.Open("file.txt")
defer file.Close()
data := make([]byte, 100)
n, err := file.Read(data)
```

### 3. HTTP IO

```go
resp, err := http.Get("https://example.com")
defer resp.Body.Close()
body, err := io.ReadAll(resp.Body)
```

---

## 📝 练习题

请查看 `exercises/` 目录下的练习题。

---

## 🚀 下一步

完成本章学习后，继续学习：

- **第十一章**：综合实战项目
