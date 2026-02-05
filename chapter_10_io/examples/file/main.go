package main

import (
    "bufio"
    "fmt"
    "io"
    "os"
    "path/filepath"
    "strings"
)

// 演示文件 IO 操作
//
// Go 使用 os 包进行文件操作
// 与 Java 对比：
// Java: File, FileInputStream, FileOutputStream, BufferedReader, BufferedWriter...
// Go: *os.File (实现 io.Reader 和 io.Writer)，配合 bufio 包
func main() {
    fmt.Println("=== 文件 IO 演示 ===\n")

    // 创建测试文件路径
    testDir := "test_files"
    testFile := filepath.Join(testDir, "test.txt")

    // 创建测试目录
    os.MkdirAll(testDir, 0755)

    // 确保测试结束后清理
    defer os.RemoveAll(testDir)

    demonstrateWriteFile(testFile)
    demonstrateReadFile(testFile)
    demonstrateOpenFile(testFile)
    demonstrateAppendFile(testFile)
    demonstrateBufio(testDir)
    demonstrateFileInfo(testDir)
    demonstrateFileOperations(testDir)
}

// 演示使用 WriteFile 写入文件
// WriteFile 是最简单的写入方式，适合小文件
func demonstrateWriteFile(filename string) {
    fmt.Println("--- WriteFile (简单写入) ---")

    content := "Hello, Go!\n这是第二行\n这是第三行"

    // os.WriteFile 会创建或覆盖文件
    err := os.WriteFile(filename, []byte(content), 0644)
    if err != nil {
        fmt.Printf("写入失败: %v\n", err)
        return
    }

    fmt.Printf("成功写入文件: %s\n", filename)

    fmt.Println()
}

// 演示使用 ReadFile 读取文件
// ReadFile 是最简单的读取方式，适合小文件
func demonstrateReadFile(filename string) {
    fmt.Println("--- ReadFile (简单读取) ---")

    // os.ReadFile 会一次性读取整个文件
    content, err := os.ReadFile(filename)
    if err != nil {
        fmt.Printf("读取失败: %v\n", err)
        return
    }

    fmt.Printf("文件内容:\n%s\n", string(content))

    fmt.Println()
}

// 演示使用 Open 和 Read 读取文件
// 适合需要流式处理大文件的情况
func demonstrateOpenFile(filename string) {
    fmt.Println("--- Open 和 Read (流式读取) ---")

    // 打开文件
    file, err := os.Open(filename)
    if err != nil {
        fmt.Printf("打开文件失败: %v\n", err)
        return
    }
    defer file.Close() // 确保文件被关闭

    // 分配缓冲区
    buf := make([]byte, 32) // 每次读取 32 字节

    for {
        n, err := file.Read(buf)
        if err != nil {
            if err == io.EOF {
                fmt.Printf("读取完成\n")
                break
            }
            fmt.Printf("读取错误: %v\n", err)
            return
        }

        fmt.Printf("读取 %d 字节: %q\n", n, string(buf[:n]))
    }

    fmt.Println()
}

// 演示使用 Create 写入文件
func demonstrateCreateFile(filename string) {
    fmt.Println("--- Create (创建并写入) ---")

    // os.Create 会创建或覆盖文件
    file, err := os.Create(filename)
    if err != nil {
        fmt.Printf("创建文件失败: %v\n", err)
        return
    }
    defer file.Close()

    // 写入数据
    _, err = file.WriteString("通过 Create 写入的数据")
    if err != nil {
        fmt.Printf("写入失败: %v\n", err)
        return
    }

    fmt.Println("文件创建并写入成功")

    fmt.Println()
}

// 演示追加写入
func demonstrateAppendFile(filename string) {
    fmt.Println("--- 追加写入 ---")

    // 以追加模式打开文件
    file, err := os.OpenFile(filename, os.O_APPEND|os.O_WRONLY, 0644)
    if err != nil {
        fmt.Printf("打开文件失败: %v\n", err)
        return
    }
    defer file.Close()

    // 追加数据
    _, err = file.WriteString("\n这是追加的内容")
    if err != nil {
        fmt.Printf("追加失败: %v\n", err)
        return
    }

    fmt.Println("追加成功")

    // 读取并显示新内容
    content, _ := os.ReadFile(filename)
    fmt.Printf("更新后的内容:\n%s\n", string(content))

    fmt.Println()
}

// 演示 bufio 包的使用
// bufio 提供带缓冲的 IO，比直接读写更高效
func demonstrateBufio(testDir string) {
    fmt.Println("--- bufio 包 (缓冲 IO) ---")

    filename := filepath.Join(testDir, "bufio_test.txt")

    // 使用 bufio.Writer 写入
    file, err := os.Create(filename)
    if err != nil {
        fmt.Printf("创建文件失败: %v\n", err)
        return
    }
    defer file.Close()

    writer := bufio.NewWriter(file)
    writer.WriteString("Line 1\n")
    writer.WriteString("Line 2\n")
    writer.WriteString("Line 3\n")
    writer.Flush() // 重要：缓冲内容需要 Flush

    fmt.Println("使用 bufio.Writer 写入完成")

    // 使用 bufio.Reader 读取
    file2, err := os.Open(filename)
    if err != nil {
        fmt.Printf("打开文件失败: %v\n", err)
        return
    }
    defer file2.Close()

    reader := bufio.NewReader(file2)

    fmt.Println("逐行读取:")
    lineNum := 1
    for {
        line, err := reader.ReadString('\n')
        if err != nil {
            if err == io.EOF {
                break
            }
            fmt.Printf("读取错误: %v\n", err)
            return
        }
        fmt.Printf("  Line %d: %s", lineNum, strings.TrimSuffix(line, "\n"))
        lineNum++
    }

    fmt.Println()
}

// 演示读取文件信息
func demonstrateFileInfo(testDir string) {
    fmt.Println("--- 文件信息 ---")

    // 获取文件信息
    info, err := os.Stat(testDir)
    if err != nil {
        fmt.Printf("获取文件信息失败: %v\n", err)
        return
    }

    fmt.Printf("名称: %s\n", info.Name())
    fmt.Printf("大小: %d 字节\n", info.Size())
    fmt.Printf("是否目录: %v\n", info.IsDir())
    fmt.Printf("权限: %v\n", info.Mode())
    fmt.Printf("修改时间: %v\n", info.ModTime())

    fmt.Println()
}

// 演示常见文件操作
func demonstrateFileOperations(testDir string) {
    fmt.Println("--- 常见文件操作 ---")

    // 创建文件
    file1 := filepath.Join(testDir, "file1.txt")
    file2 := filepath.Join(testDir, "file2.txt")

    os.WriteFile(file1, []byte("File 1 content"), 0644)

    // 重命名文件
    err := os.Rename(file1, file2)
    if err != nil {
        fmt.Printf("重命名失败: %v\n", err)
    } else {
        fmt.Printf("文件已重命名: %s -> %s\n", file1, file2)
    }

    // 检查文件是否存在
    _, err = os.Stat(file2)
    if err == nil {
        fmt.Printf("文件存在: %s\n", file2)
    }

    // 删除文件
    err = os.Remove(file2)
    if err != nil {
        fmt.Printf("删除失败: %v\n", err)
    } else {
        fmt.Printf("文件已删除: %s\n", file2)
    }

    // 读取目录内容
    entries, err := os.ReadDir(testDir)
    if err != nil {
        fmt.Printf("读取目录失败: %v\n", err)
        return
    }

    fmt.Println("目录内容:")
    for _, entry := range entries {
        if entry.IsDir() {
            fmt.Printf("  [DIR]  %s\n", entry.Name())
        } else {
            info, _ := entry.Info()
            fmt.Printf("  [FILE] %s (%d bytes)\n", entry.Name(), info.Size())
        }
    }

    fmt.Println()
}

// 演示文件打开标志
func demonstrateFileFlags() {
    fmt.Println("--- 文件打开标志 ---")

    fmt.Println("常用文件打开标志:")
    fmt.Println("  os.O_RDONLY  - 只读")
    fmt.Println("  os.O_WRONLY  - 只写")
    fmt.Println("  os.O_RDWR    - 读写")
    fmt.Println("  os.O_CREATE  - 不存在时创建")
    fmt.Println("  os.O_APPEND  - 追加模式")
    fmt.Println("  os.O_EXCL    - 与 O_CREATE 一起使用，文件必须不存在")
    fmt.Println("  os.O_TRUNC   - 打开时截断文件")

    fmt.Println()
    fmt.Println("文件权限 (八进制):")
    fmt.Println("  0644 - rw-r--r-- (所有者读写，组和其他只读)")
    fmt.Println("  0600 - rw------- (所有者读写)")
    fmt.Println("  0755 - rwxr-xr-x (所有者读写执行，组和其他读执行)")
    fmt.Println("  0777 - rwxrwxrwx (所有权限)")

    fmt.Println()
}
