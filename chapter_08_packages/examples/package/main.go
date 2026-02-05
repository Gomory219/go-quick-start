package main

import (
    "fmt"
    "math"
    "os"
    "strings"
)

// 演示包的声明和导入使用
func main() {
    fmt.Println("=== 包的声明和导入演示 ===\n")

    demonstrateBasicImports()
    demonstrateImportAlias()
    demonstrateNamedImport()
    demonstrateBlankImport()
}

// 演示基本导入
// Go 的导入规则：
// 1. 必须导入所有使用的包
// 2. 未使用的包会导致编译错误
// 3. import 语句建议按顺序分组：标准库、第三方库、本地包
func demonstrateBasicImports() {
    fmt.Println("--- 基本导入演示 ---")

    // 标准库包的导入
    // 与 Java 不同：Java 使用 import com.example.Class，Go 使用 import "package/path"

    // 使用 fmt 包进行格式化输出
    fmt.Println("使用 fmt.Println 输出")

    // 使用 strings 包处理字符串
    str := "Hello, Go!"
    fmt.Printf("转大写: %s\n", strings.ToUpper(str))

    // 使用 math 包进行数学运算
    fmt.Printf("圆周率 Pi: %f\n", math.Pi)
    fmt.Printf("sin(π/2): %f\n", math.Sin(math.Pi/2))

    // 使用 os 包访问系统信息
    path, _ := os.Getwd()
    fmt.Printf("当前目录: %s\n", path)

    fmt.Println()
}

// 演示导入别名
// 当包名冲突或为了简洁时，可以给包起别名
func demonstrateImportAlias() {
    fmt.Println("--- 导入别名演示 ---")

    // 在这个示例中，我们已经在顶部导入了 fmt 和 os
    // 实际使用别名时，会在 import 语句中使用：
    // import stdfmt "fmt"
    // 然后使用 stdfmt.Println("...")

    fmt.Println("导入别名用于：")
    fmt.Println("1. 避免包名冲突")
    fmt.Println("2. 简化包名（如长包名）")
    fmt.Println("3. 区分同名包的不同版本")

    fmt.Println()
}

// 演示点导入 (dot import)
// 这种方式会直接导入包的导出标识符，无需包名前缀
// 一般不推荐使用，容易造成命名冲突
func demonstrateNamedImport() {
    fmt.Println("--- 点导入演示 ---")

    // 示例代码（注释掉，因为不推荐在大型项目中使用）
    /*
        import . "fmt" // 点导入

        // 可以直接使用 Println，无需 fmt.Println
        Println("直接使用 Println")
    */

    fmt.Println("点导入示例（已注释）:")
    fmt.Println(`import . "fmt"`)
    fmt.Println(`Println("直接使用 Println")  // 无需 fmt.Println`)

    fmt.Println("注意：点导入通常不推荐，除非在测试代码中使用")
    fmt.Println()
}

// 演示空白导入 (blank import)
// 使用 _ 导入包，只执行包的 init 函数，不直接使用包的功能
func demonstrateBlankImport() {
    fmt.Println("--- 空白导入演示 ---")

    fmt.Println("空白导入用于：")
    fmt.Println("1. 注册驱动（如数据库驱动）")
    fmt.Println("2. 执行包的初始化逻辑")
    fmt.Println("3. 导入包但不使用其标识符")

    fmt.Println("示例代码：")
    fmt.Println(`import _ "database/sql"` + "\n" +
        `import _ "github.com/mattn/go-sqlite3"`)

    fmt.Println()
    fmt.Println("注意：database/sql 包使用 _ 导入驱动，驱动的 init 函数会自动注册")

    fmt.Println()
}
