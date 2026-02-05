package main

import (
    "bytes"
    "fmt"
    "io"
    "os"
    "strings"
)

// 演示 io.Reader 和 io.Writer 接口
//
// Go 的 IO 系统基于两个核心接口，这是 Go 接口设计的经典案例：
// - io.Reader: 数据读取接口
// - io.Writer: 数据写入接口
//
// 与 Java 对比：
// Java 分为 InputStream/OutputStream（字节流）和 Reader/Writer（字符流）
// Go 统一为 io.Reader/io.Writer，更简洁
func main() {
    fmt.Println("=== io.Reader / io.Writer 接口演示 ===\n")

    demonstrateBasicReadWrite()
    demonstrateStringsReader()
    demonstrateBytesBuffer()
    demonstrateIoCopy()
    demonstrateCustomReader()
    demonstrateMultiReader()
    demonstrateLimitedReader()
}

// 演示基本的 Read/Write 操作
func demonstrateBasicReadWrite() {
    fmt.Println("--- 基本 Read/Write ---")

    // 创建一个 bytes.Buffer 作为 Writer
    var buf bytes.Buffer

    // Write 方法：写入数据
    n, err := buf.Write([]byte("Hello, "))
    if err != nil {
        fmt.Printf("Write error: %v\n", err)
    }
    fmt.Printf("写入 %d 字节\n", n)

    // WriteString 方法：写入字符串
    n, err = buf.WriteString("Go!")
    if err != nil {
        fmt.Printf("WriteString error: %v\n", err)
    }
    fmt.Printf("写入 %d 字节\n", n)

    // Read 方法：读取数据
    data := make([]byte, 10)
    n, err = buf.Read(data)
    if err != nil && err != io.EOF {
        fmt.Printf("Read error: %v\n", err)
    }
    fmt.Printf("读取 %d 字节: %s\n", n, data[:n])

    // 继续读取剩余数据
    n, err = buf.Read(data)
    if err != nil {
        if err == io.EOF {
            fmt.Printf("读取到 EOF\n")
        } else {
            fmt.Printf("Read error: %v\n", err)
        }
    }
    fmt.Printf("读取 %d 字节: %s\n", n, data[:n])

    fmt.Println()
}

// 演示 strings.Reader
func demonstrateStringsReader() {
    fmt.Println("--- strings.Reader ---")

    // 创建 strings.Reader
    r := strings.NewReader("Hello, Go Programming!")

    // 读取部分数据
    buf := make([]byte, 5)
    n, err := r.Read(buf)
    if err != nil {
        fmt.Printf("Read error: %v\n", err)
    }
    fmt.Printf("读取 %d 字节: %s\n", n, buf[:n])

    // 使用 ReadAt 从指定位置读取
    buf2 := make([]byte, 3)
    n, _ = r.ReadAt(buf2, 7) // 从位置 7 开始读取 "Go"
    fmt.Printf("从位置 7 读取 %d 字节: %s\n", n, buf2[:n])

    // 获取剩余字节数
    remaining := r.Len()
    fmt.Printf("剩余可读字节数: %d\n", remaining)

    fmt.Println()
}

// 演示 bytes.Buffer 的读写
func demonstrateBytesBuffer() {
    fmt.Println("--- bytes.Buffer ---")

    // 创建 Buffer
    var buf bytes.Buffer

    // 各种写入方式
    buf.WriteString("Hello")
    buf.WriteByte(' ')
    buf.Write([]byte("World"))

    fmt.Printf("Buffer 内容: %s\n", buf.String())
    fmt.Printf("Buffer 字节: %v\n", buf.Bytes())

    // 读取
    readBuf := make([]byte, 5)
    buf.Read(readBuf)
    fmt.Printf("读取: %s\n", readBuf)

    // 下一次读取从当前位置继续
    buf.Read(readBuf)
    fmt.Printf("读取: %s\n", readBuf)

    // Next 方法：读取 n 字节并返回切片
    next := buf.Next(5)
    fmt.Printf("Next(5): %s\n", next)

    fmt.Println()
}

// 演示 io.Copy 函数
// io.Copy 是一个高效的拷贝函数，内部使用缓冲
func demonstrateIoCopy() {
    fmt.Println("--- io.Copy ---")

    // 源数据
    src := strings.NewReader("这是一些需要复制的数据")

    // 目标 Buffer
    var dst bytes.Buffer

    // 使用 io.Copy 复制数据
    n, err := io.Copy(&dst, src)
    if err != nil {
        fmt.Printf("Copy error: %v\n", err)
    }
    fmt.Printf("复制了 %d 字节\n", n)
    fmt.Printf("目标内容: %s\n", dst.String())

    // io.CopyN: 限制复制的字节数
    src2 := strings.NewReader("这是一些需要复制的数据")
    var dst2 bytes.Buffer
    n, _ = io.CopyN(&dst2, src2, 8)
    fmt.Printf("限制复制 %d 字节: %s\n", n, dst2.String())

    fmt.Println()
}

// 演示自定义 Reader
// 实现 io.Reader 接口只需要实现 Read 方法
func demonstrateCustomReader() {
    fmt.Println("--- 自定义 Reader ---")

    // 创建自定义 Reader
    r := &UpperCaseReader{src: "hello, go programming!"}

    // 读取数据（会被自动转为大写）
    buf := make([]byte, 20)
    n, err := r.Read(buf)
    if err != nil {
        fmt.Printf("Read error: %v\n", err)
    }
    fmt.Printf("读取 %d 字节: %s\n", n, buf[:n])

    // 继续读取
    n, err = r.Read(buf)
    if err == io.EOF {
        fmt.Printf("读取完成，读取到 EOF\n")
    }
    fmt.Printf("读取 %d 字节: %s\n", n, buf[:n])

    fmt.Println()
}

// UpperCaseReader 将读取的字符转为大写
type UpperCaseReader struct {
    src string
    pos int
}

// Read 实现 io.Reader 接口
func (r *UpperCaseReader) Read(p []byte) (n int, err error) {
    if r.pos >= len(r.src) {
        return 0, io.EOF
    }

    // 将字符转为大写并写入 p
    for i := 0; i < len(p) && r.pos < len(r.src); i++ {
        ch := r.src[r.pos]
        if ch >= 'a' && ch <= 'z' {
            p[i] = ch - 32 // 转为大写
        } else {
            p[i] = ch
        }
        r.pos++
        n++
    }

    return n, nil
}

// 演示 MultiReader
// MultiReader 将多个 Reader 串联起来，像一个 Reader 一样
func demonstrateMultiReader() {
    fmt.Println("--- MultiReader ---")

    r1 := strings.NewReader("Hello, ")
    r2 := strings.NewReader("Go")
    r3 := strings.NewReader("!")

    // 创建 MultiReader
    multi := io.MultiReader(r1, r2, r3)

    // 读取所有数据
    data, err := io.ReadAll(multi)
    if err != nil {
        fmt.Printf("ReadAll error: %v\n", err)
    }
    fmt.Printf("MultiReader 读取: %s\n", data)

    fmt.Println()
}

// 演示 LimitReader
// LimitReader 限制 Reader 最多读取 n 字节
func demonstrateLimitedReader() {
    fmt.Println("--- LimitReader ---")

    src := strings.NewReader("这是一段很长的文本，但我们只想读取部分")

    // 限制最多读取 10 字节
    limited := io.LimitReader(src, 10)

    data, err := io.ReadAll(limited)
    if err != nil {
        fmt.Printf("ReadAll error: %v\n", err)
    }
    fmt.Printf("限制读取 10 字节: %s\n", data)

    fmt.Println()
}

// 演示 TeeReader
// TeeReader 将 Reader 的数据同时写入 Writer
func demonstrateTeeReader() {
    fmt.Println("--- TeeReader ---")

    src := strings.NewReader("Hello, Go!")
    var teeWriter bytes.Buffer

    // 创建 TeeReader
    tee := io.TeeReader(src, &teeWriter)

    // 读取数据（同时写入 teeWriter）
    data, _ := io.ReadAll(tee)
    fmt.Printf("读取数据: %s\n", data)
    fmt.Printf("TeeWriter 数据: %s\n", teeWriter.String())

    fmt.Println()
}

// 演示标准输入输出
func demonstrateStdinStdout() {
    fmt.Println("--- 标准输入输出 ---")

    // os.Stdout 实现 io.Writer
    os.Stdout.Write([]byte("这是通过 os.Stdout.Write 输出的\n"))

    // os.Stdin 实现 io.Reader
    // 注意：这个示例会阻塞等待输入，实际运行时可能需要手动输入
    fmt.Println("实际运行时，下面这行代码会等待输入：")
    fmt.Println("data := make([]byte, 100)")
    fmt.Println("n, _ := os.Stdin.Read(data)")

    fmt.Println()
}
