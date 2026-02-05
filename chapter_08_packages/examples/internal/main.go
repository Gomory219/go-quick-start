package main

import (
    "fmt"
    // ✅ 可以导入 internal 包，因为 main.go 在 internal 的父目录
    // internal 包只能在模块内部被导入，外部模块无法访问
    "example.com/gomod-demo/internal/internal"
    "example.com/gomod-demo/internal/public"
)

// 演示 internal 目录的保护机制
// 注意：go.mod 文件中定义了 module example.com/gomod-demo
// 因此导入路径需要使用完整的模块路径
func main() {
    fmt.Println("=== Internal 目录保护演示 ===\n")

    // 演示可以使用 internal 包（因为我们在同一模块内）
    demonstrateInternalUsage()

    // 演示 public 包的使用
    demonstratePublicUsage()
}

// 演示 internal 包的使用
// internal 包只能在模块内部被访问
// 类似于 Java 的 private 包访问控制
func demonstrateInternalUsage() {
    fmt.Println("--- 使用 internal 包 ---")

    // 创建 Secret 实例
    secret1 := internal.NewSecret("001", "我是秘密内容")
    secret2 := internal.NewSecret("002", "这也是秘密")

    // 使用 public 方法
    fmt.Printf("Secret ID: %s\n", secret1.ID)
    fmt.Printf("Secret Value: %s\n", secret1.GetValue())

    // 尝试访问私有字段（会编译错误）
    // secret1.value = "修改" // ❌ 编译错误：value 是私有的

    // 使用方法修改值
    secret1.SetValue("新的秘密值")
    fmt.Printf("更新后的 Secret Value: %s\n", secret1.GetValue())

    // 执行内部操作
    fmt.Printf("执行操作: %s\n", secret1.PerformSecretOperation())

    // 使用哈希功能
    fmt.Printf("哈希值: %s\n", secret1.GetHashedValue())

    // 使用全局存储
    internal.AddSecret(secret1)
    internal.AddSecret(secret2)
    fmt.Printf("当前秘密数量: %d\n", internal.GetSecretCount())

    // 清空
    internal.ClearSecrets()
    fmt.Printf("清空后秘密数量: %d\n", internal.GetSecretCount())

    fmt.Println()
}

// 演示 public 包的使用
// public 包（非 internal）可以被任何地方导入
func demonstratePublicUsage() {
    fmt.Println("--- 使用 public 包 ---")

    // 使用 Helper
    helper := public.NewHelper("DemoHelper")
    helper.Increment()
    helper.Increment()
    helper.Increment()
    fmt.Printf("Helper: %s, Count: %s\n", helper.Name, public.FormatInt(helper.GetCount()))

    // 使用格式化函数
    fmt.Printf("格式化整数: %s\n", public.FormatInt(42))
    fmt.Printf("格式化浮点: %s\n", public.FormatFloat(3.1415926))

    // 使用字符串函数
    str := "Hello Go"
    fmt.Printf("原字符串: %s\n", str)
    fmt.Printf("反转字符串: %s\n", public.ReverseString(str))

    // 使用数学函数
    fmt.Printf("10 是偶数: %v\n", public.IsEven(10))
    fmt.Printf("11 是奇数: %v\n", public.IsOdd(11))
    fmt.Printf("Min(5, 3): %d\n", public.Min(5, 3))
    fmt.Printf("Max(5, 3): %d\n", public.Max(5, 3))

    // 使用统计函数
    numbers := []int{1, 2, 3, 4, 5}
    fmt.Printf("数字: %v\n", numbers)
    fmt.Printf("求和: %d\n", public.Sum(numbers))
    fmt.Printf("平均: %.2f\n", public.Average(numbers))

    fmt.Println()
}
