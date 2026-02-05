// go.mod 文件演示
// 这是 Go Modules 的核心配置文件
// 相当于 Java 的 pom.xml 或 build.gradle

module example.com/gomod-demo

// 指定最低 Go 版本
go 1.21

// 声明依赖包
// 格式：包路径 版本
require (
    // 第三方库示例（注释状态，实际项目需要真实导入才能使用）
    // github.com/gin-gonic/gin v1.9.1
    // github.com/spf13/viper v1.16.0
)

// replace 指令示例（注释状态）
// 用于替换依赖，常用于本地开发
// replace github.com/example/pkg => ../local-pkg
