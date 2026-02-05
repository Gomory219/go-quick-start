package main

import (
    "bytes"
    "fmt"
    "strings"
)

// 演示内存 IO 工具
//
// Go 提供了高效的内存 IO 工具：
// - bytes.Buffer: 用于读写 []byte，实现 io.Reader 和 io.Writer
// - strings.Builder: 用于高效构建字符串
//
// 与 Java 对比：
// Java: ByteArrayOutputStream, StringBuilder
// Go: bytes.Buffer, strings.Builder
func main() {
    fmt.Println("=== 内存 IO 演示 ===\n")

    demonstrateBytesBuffer()
    demonstrateStringsBuilder()
    demonstrateBufferVsBuilder()
    demonstrateStringReader()
    demonstrateBufferOperations()
}

// 演示 bytes.Buffer 的使用
func demonstrateBytesBuffer() {
    fmt.Println("--- bytes.Buffer ---")

    // 创建 Buffer
    var buf bytes.Buffer

    // 各种写入方式
    buf.WriteString("Hello")
    buf.WriteByte(',')
    buf.WriteByte(' ')
    buf.Write([]byte("Go"))

    fmt.Printf("Buffer 内容: %s\n", buf.String())
    fmt.Printf("Buffer 字节: %v\n", buf.Bytes())
    fmt.Printf("Buffer 长度: %d\n", buf.Len())
    fmt.Printf("Buffer 容量: %d\n", buf.Cap())

    fmt.Println()

    // 读取操作
    fmt.Println("读取操作:")

    // Read 读取指定字节数
    readBuf := make([]byte, 5)
    n, _ := buf.Read(readBuf)
    fmt.Printf("Read(5): %q\n", readBuf[:n])

    // Next 读取并返回切片
    next := buf.Next(2)
    fmt.Printf("Next(2): %q\n", next)

    // ReadByte 读取一个字节
    b, _ := buf.ReadByte()
    fmt.Printf("ReadByte(): %q\n", b)

    // ReadBytes 读取直到分隔符
    line, _ := buf.ReadBytes('o')
    fmt.Printf("ReadBytes('o'): %q\n", line)

    fmt.Println()
}

// 演示 strings.Builder 的使用
// strings.Builder 专门用于构建字符串，比 + 拼接更高效
func demonstrateStringsBuilder() {
    fmt.Println("--- strings.Builder ---")

    // 创建 Builder
    var builder strings.Builder

    // 预分配容量（性能优化）
    builder.Grow(100)

    // 写入字符串
    builder.WriteString("Hello")
    builder.WriteString(" ")
    builder.WriteString("Go")
    builder.WriteString("!")

    fmt.Printf("Builder 内容: %s\n", builder.String())
    fmt.Printf("Builder 长度: %d\n", builder.Len())
    fmt.Printf("Builder 容量: %d\n", builder.Cap())

    fmt.Println()

    // 其他写入方式
    builder.Reset() // 重置

    builder.WriteString("Line 1\n")
    builder.WriteString("Line 2\n")
    builder.WriteString("Line 3\n")

    fmt.Printf("重置后内容:\n%s", builder.String())

    fmt.Println()
}

// 演示 bytes.Buffer 和 strings.Builder 的区别和适用场景
func demonstrateBufferVsBuilder() {
    fmt.Println("--- bytes.Buffer vs strings.Builder ---")

    // bytes.Buffer: 适合读写场景，可以读取和修改
    fmt.Println("bytes.Buffer 特点:")
    fmt.Println("  - 存储 []byte")
    fmt.Println("  - 可读可写")
    fmt.Println("  - 实现 io.Reader 和 io.Writer")
    fmt.Println("  - 可以作为中间缓冲")

    // strings.Builder: 适合只写场景，专注于构建字符串
    fmt.Println("\nstrings.Builder 特点:")
    fmt.Println("  - 内部使用 []byte")
    fmt.Println("  - 只写（不能读取）")
    fmt.Println("  - 更高效的字符串拼接")
    fmt.Println("  - 避免不必要的转换")

    fmt.Println()
}

// 演示字符串拼接性能
func demonstrateStringConcatenation() {
    fmt.Println("--- 字符串拼接性能 ---")

    // 方式 1: + 拼接（不推荐，每次都创建新字符串）
    var s1 string
    s1 = s1 + "Hello"
    s1 = s1 + " "
    s1 = s1 + "Go"
    s1 = s1 + "!"
    fmt.Printf("+ 拼接: %s\n", s1)

    // 方式 2: strings.Join（适合已知长度的切片）
    parts := []string{"Hello", " ", "Go", "!"}
    s2 := strings.Join(parts, "")
    fmt.Printf("strings.Join: %s\n", s2)

    // 方式 3: strings.Builder（推荐，高效）
    var builder strings.Builder
    builder.WriteString("Hello")
    builder.WriteString(" ")
    builder.WriteString("Go")
    builder.WriteString("!")
    s3 := builder.String()
    fmt.Printf("strings.Builder: %s\n", s3)

    fmt.Println()
    fmt.Println("性能排序: strings.Builder > strings.Join > + 拼接")

    fmt.Println()
}

// 演示 strings.Reader
// strings.Reader 将字符串包装为 io.Reader
func demonstrateStringReader() {
    fmt.Println("--- strings.Reader ---")

    str := "Hello, Go Programming!"

    // 创建 Reader
    r := strings.NewReader(str)

    fmt.Printf("原始字符串: %s\n", str)
    fmt.Printf("字符串长度: %d\n", r.Len())

    fmt.Println()

    // Read 方法
    buf := make([]byte, 5)
    n, _ := r.Read(buf)
    fmt.Printf("Read(5): %q (剩余: %d)\n", buf[:n], r.Len())

    // ReadAt 从指定位置读取（不改变读取位置）
    buf2 := make([]byte, 2)
    r.ReadAt(buf2, 7)
    fmt.Printf("ReadAt(7, 2): %q (剩余: %d)\n", buf2, r.Len())

    // Seek 改变读取位置
    offset, _ := r.Seek(0, 0) // 回到开头
    fmt.Printf("Seek(0, 0): 偏移量 %d\n", offset)
    buf3 := make([]byte, 5)
    r.Read(buf3)
    fmt.Printf("从开头 Read(5): %q\n", buf3)

    // ReadByte 读取一个字节
    b, _ := r.ReadByte()
    fmt.Printf("ReadByte(): %q\n", b)

    // ReadRune 读取一个 rune（UTF-8 字符）
    runeVal, size, _ := r.ReadRune()
    fmt.Printf("ReadRune(): %q (size: %d)\n", runeVal, size)

    fmt.Println()
}

// 演示 bytes.Buffer 的各种操作
func demonstrateBufferOperations() {
    fmt.Println("--- bytes.Buffer 操作 ---")

    var buf bytes.Buffer

    // WriteString
    buf.WriteString("Hello, ")

    // WriteByte
    buf.WriteByte('G')
    buf.WriteByte('o')

    // WriteRune
    buf.WriteRune('!')
    buf.WriteRune(' ')
    buf.WriteRune('世')
    buf.WriteRune('界')

    fmt.Printf("内容: %s\n", buf.String())

    // Truncate 截断
    buf.Truncate(7)
    fmt.Printf("Truncate(7) 后: %s\n", buf.String())

    // 恢复
    buf.WriteString(" Go Programming!")

    // Next 读取并前进位置
    data := buf.Next(6)
    fmt.Printf("Next(6): %q (剩余: %s)\n", data, buf.String())

    // ReadByte 读取一个字节
    b, _ := buf.ReadByte()
    fmt.Printf("ReadByte(): %q (剩余: %s)\n", b, buf.String())

    // UnreadByte 回退一个字节
    buf.UnreadByte()
    b, _ = buf.ReadByte()
    fmt.Printf("UnreadByte + ReadByte(): %q\n", b)

    // ReadBytes 读取到分隔符
    line, _ := buf.ReadBytes(' ')
    fmt.Printf("ReadBytes(' '): %q\n", line)

    // Reset 清空
    buf.Reset()
    fmt.Printf("Reset 后: 长度=%d, 容量=%d\n", buf.Len(), buf.Cap())

    fmt.Println()
}

// 演示缓冲区的使用场景
func demonstrateBufferUsage() {
    fmt.Println("--- 缓冲区使用场景 ---")

    // 场景 1: 数据收集
    fmt.Println("场景 1: 数据收集")
    var buf1 bytes.Buffer
    for i := 1; i <= 5; i++ {
        buf1.WriteString(fmt.Sprintf("Item %d, ", i))
    }
    fmt.Printf("收集的数据: %s\n", buf1.String())

    // 场景 2: 数据转换
    fmt.Println("\n场景 2: 数据转换")
    data := []byte{72, 101, 108, 108, 111} // "Hello"
    var buf2 bytes.Buffer
    buf2.Write(data)
    str := buf2.String()
    fmt.Printf("字节数组转字符串: %s\n", str)

    // 场景 3: 流式处理
    fmt.Println("\n场景 3: 流式处理")
    var builder strings.Builder
    lines := []string{"Line 1", "Line 2", "Line 3"}
    for i, line := range lines {
        if i > 0 {
            builder.WriteString("\n")
        }
        builder.WriteString(line)
    }
    fmt.Printf("流式构建:\n%s\n", builder.String())

    fmt.Println()
}
