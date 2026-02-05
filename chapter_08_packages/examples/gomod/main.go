package main

import (
    "fmt"
    "os"
    "runtime"
)

// 演示 go.mod 的使用和 Go Modules 基本操作
func main() {
    fmt.Println("=== Go Modules (go.mod) 演示 ===\n")

    demonstrateGoModuleInfo()
    demonstrateModuleVersion()
    demonstrateGoPathVsModules()
    demonstrateGoCommands()
}

// 演示获取当前模块信息
func demonstrateGoModuleInfo() {
    fmt.Println("--- 当前模块信息 ---")

    // runtime/debug 包可以获取构建时的模块信息
    // 但为了保持简单，我们使用 runtime 包获取基本信息

    fmt.Printf("Go 版本: %s\n", runtime.Version())
    fmt.Printf("GoRoot: %s\n", runtime.GOROOT())
    fmt.Printf("GoArch: %s\n", runtime.GOARCH)
    fmt.Printf("GoOS: %s\n", runtime.GOOS)

    // 获取当前工作目录
    if wd, err := os.Getwd(); err == nil {
        fmt.Printf("当前工作目录: %s\n", wd)
    }

    fmt.Println()
}

// 演示模块版本管理概念
func demonstrateModuleVersion() {
    fmt.Println("--- 模块版本管理 ---")

    fmt.Println("Go Modules 使用语义化版本 (Semantic Versioning):")
    fmt.Println()
    fmt.Println("格式: v主版本.次版本.修订号")
    fmt.Println()
    fmt.Println("示例:")
    fmt.Println("  v1.0.0     - 第一个稳定版本")
    fmt.Println("  v1.2.3     - 稳定版本")
    fmt.Println("  v2.0.0     - 重大变更版本（主版本升级）")
    fmt.Println("  v1.0.0-beta.1 - 预发布版本")

    fmt.Println()
    fmt.Println("与 Java Maven/Gradle 对比:")
    fmt.Println("  Java: 1.2.3-SNAPSHOT, 1.2.3-RC1, [1.2.3,2.0.0)")
    fmt.Println("  Go:    v1.2.3, v1.2.3-beta.1, v2.x.x")

    fmt.Println()
}

// 演示 GOPATH 与 Go Modules 的区别
func demonstrateGoPathVsModules() {
    fmt.Println("--- GOPATH vs Go Modules ---")

    fmt.Println("GOPATH 模式（旧版）:")
    fmt.Println("  - 所有代码都在 $GOPATH/src 下")
    fmt.Println("  - 依赖放在 $GOPATH/pkg/mod")
    fmt.Println("  - vendor 目录手动管理")

    fmt.Println()
    fmt.Println("Go Modules 模式（新版）:")
    fmt.Println("  - 代码可以在任何目录")
    fmt.Println("  - 依赖自动管理")
    fmt.Println("  - go.mod 和 go.sum 文件管理依赖")
    fmt.Println("  - 更好地支持版本控制和团队协作")

    fmt.Println()
    fmt.Println("Java 对应:")
    fmt.Println("  - GOPATH ≈ 项目结构")
    fmt.Println("  - Go Modules ≈ Maven/Gradle")
    fmt.Println("  - go.mod ≈ pom.xml / build.gradle")
    fmt.Println("  - go.sum ≈ SHA-1 校验文件")

    fmt.Println()
}

// 演示常用的 Go 命令
func demonstrateGoCommands() {
    fmt.Println("--- 常用 Go 命令 ---")

    commands := map[string]string{
        "go mod init":        "初始化新模块，创建 go.mod",
        "go mod tidy":        "整理依赖，添加缺失的，移除未使用的",
        "go mod download":    "下载依赖到本地缓存",
        "go mod verify":      "验证依赖完整性",
        "go mod graph":       "打印依赖关系图",
        "go mod vendor":      "将依赖复制到 vendor 目录",
        "go mod why":         "解释为什么需要某个包",
        "go build":           "编译包和依赖",
        "go run":             "编译并运行程序",
        "go test":            "运行测试",
        "go list -m all":     "列出所有依赖（包括间接依赖）",
    }

    for cmd, desc := range commands {
        fmt.Printf("  %-20s - %s\n", cmd, desc)
    }

    fmt.Println()
    fmt.Println("Java Maven 对应命令:")
    fmt.Println("  go mod tidy      ≈ mvn dependency:purge-local-repository")
    fmt.Println("  go mod download  ≈ mvn dependency:resolve")
    fmt.Println("  go build         ≈ mvn clean package")
    fmt.Println("  go test          ≈ mvn test")

    fmt.Println()
}
