package main

import (
    "fmt"
    "os"
    // TODO: 导入 logger 包
)

func main() {
    fmt.Println("=== 日志库演示 ===\n")

    // TODO: 创建日志器（设置为 Debug 级别）
    // TODO: 设置输出为 os.Stdout
    // TODO: 测试各个级别的日志输出
    // TODO: 创建新的日志器（设置为 Error 级别）
    // TODO: 验证只有 Error 级别及以上的日志被输出

    fmt.Println("请完成练习：")
    fmt.Println("1. 在 logger/ 包中实现 logger.go, level.go, format.go")
    fmt.Println("2. 在 internal/output/ 中实现 writer.go")
    fmt.Println("3. 在 main.go 中测试日志库")
}
