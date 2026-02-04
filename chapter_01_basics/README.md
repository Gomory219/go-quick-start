# 第一章：Go 项目结构 & 基础语法

## 📚 学习目标

通过本章学习，你将能够：

1. 理解 Go 项目的标准结构，并与 Java Maven/Gradle 项目进行对比
2. 掌握 Go Modules（go.mod）的使用方式
3. 理解 Go 的变量、常量声明方式及其设计哲学
4. 熟悉 Go 的基本数据类型
5. 理解 `main` 包和 `main` 函数的作用
6. 掌握 `go run` 和 `go build` 的使用

---

## 🎯 核心概念

### 1. Go 项目结构 vs Java 项目结构

#### Java（Maven/Gradle）项目结构
```
my-project/
├── pom.xml / build.gradle          # 依赖管理
├── src/
│   ├── main/
│   │   ├── java/                   # Java 源代码
│   │   └── resources/              # 配置文件
│   └── test/
│       └── java/                   # 测试代码
└── target/ / build/                # 编译输出
```

#### Go 项目结构
```
my-project/
├── go.mod                          # 依赖管理（类似 pom.xml）
├── go.sum                          # 依赖校验文件（自动生成）
├── main.go                         # 入口文件（可直接在根目录）
├── cmd/                            # 可执行程序入口（推荐）
│   └── app/
│       └── main.go
├── internal/                       # 内部包（外部无法导入）
├── pkg/                            # 可被外部导入的包
└── examples/                       # 示例代码
```

**关键差异：**
- Go 没有强制目录结构，但社区有约定俗成的规范
- Go 的包名就是目录名，不需要像 Java 那样用反向域名
- Go 的编译产物是单个可执行文件，不需要 JAR/WAR

---

### 2. Go Modules（go.mod）

Go Modules 是 Go 1.11+ 引入的官方依赖管理工具，类似于 Java 的 Maven/Gradle。

**对比：**

| 特性 | Java (Maven) | Go (Modules) |
|------|-------------|--------------|
| 配置文件 | `pom.xml` | `go.mod` |
| 依赖下载 | `mvn install` | `go mod download` |
| 添加依赖 | 手动编辑 `pom.xml` | `go get` 或手动编辑 |
| 依赖锁定 | `pom.xml` + `pom.lock` | `go.mod` + `go.sum` |
| 本地仓库 | `~/.m2/repository` | `$GOPATH/pkg/mod` |

**go.mod 示例：**
```go
module quick-start-cursor

go 1.21

require (
    github.com/gin-gonic/gin v1.9.1
)
```

---

### 3. 变量声明

Go 的变量声明有多种方式，体现了 Go 的设计哲学：**简洁、明确、零值可用**。

#### 方式一：var 关键字（显式类型）
```go
var name string = "Go"
var age int = 10
```

#### 方式二：类型推断
```go
var name = "Go"        // 编译器推断为 string
var age = 10          // 编译器推断为 int
```

#### 方式三：短变量声明（最常用）
```go
name := "Go"          // 只能在函数内使用
age := 10
```

#### 方式四：批量声明
```go
var (
    name string = "Go"
    age  int   = 10
    isOk bool  = true
)
```

**与 Java 对比：**
```java
// Java
String name = "Java";
int age = 10;
boolean isOk = true;
```

**Go 的设计哲学：**
- **零值可用**：未初始化的变量有默认值（string 是 ""，int 是 0，bool 是 false）
- **类型后置**：类型在变量名后面，更符合自然语言习惯
- **简洁性**：`:=` 让代码更简洁，但只能在函数内使用

---

### 4. 常量

Go 的常量使用 `const` 关键字，支持类型推断和批量声明。

```go
const Pi = 3.14159
const (
    StatusOK    = 200
    StatusError = 500
)
```

**iota：Go 的枚举神器**

`iota` 是 Go 的常量生成器，类似于 Java 的枚举，但更灵活：

```go
const (
    Monday = iota    // 0
    Tuesday          // 1
    Wednesday        // 2
    Thursday         // 3
)
```

**与 Java 枚举对比：**
```java
// Java
enum Weekday {
    MONDAY, TUESDAY, WEDNESDAY, THURSDAY
}
```

---

### 5. 基本数据类型

Go 的基本类型比 Java 更简单，没有包装类型的概念。

| Go 类型 | Java 类型 | 说明 |
|---------|-----------|------|
| `bool` | `boolean` | 布尔值 |
| `int` / `int8` / `int16` / `int32` / `int64` | `byte` / `short` / `int` / `long` | 整数（有符号） |
| `uint` / `uint8` / `uint16` / `uint32` / `uint64` | 无对应 | 整数（无符号） |
| `float32` / `float64` | `float` / `double` | 浮点数 |
| `string` | `String` | 字符串（不可变） |
| `byte` | `byte` | `uint8` 的别名 |
| `rune` | `char` | `int32` 的别名，表示 Unicode 码点 |

**关键差异：**
- Go 没有 `char` 类型，用 `rune`（Unicode 码点）和 `byte`（字节）
- Go 的字符串是值类型，不是引用类型（但底层实现类似）
- Go 没有包装类型，`int` 就是 `int`，不需要 `Integer`

---

### 6. main 包与 main 函数

Go 程序的入口必须是 `package main` 中的 `main()` 函数。

```go
package main

import "fmt"

func main() {
    fmt.Println("Hello, Go!")
}
```

**与 Java 对比：**
```java
// Java
public class Main {
    public static void main(String[] args) {
        System.out.println("Hello, Java!");
    }
}
```

**关键差异：**
- Go 不需要类，函数是顶级实体
- Go 的 `main` 函数没有返回值（Java 返回 `void`）
- Go 的 `main` 函数可以没有参数，也可以有 `os.Args`

---

### 7. go run vs go build

#### go run
```bash
go run main.go
```
- 编译并立即运行
- 不生成可执行文件
- 适合快速测试
- **类比**：`java Main.java`（Java 11+）

#### go build
```bash
go build -o app main.go
```
- 只编译，生成可执行文件
- 生成的文件可以直接运行（不需要 JVM）
- **类比**：`javac Main.java` + `java Main`

**Go 的优势：**
- 编译产物是单个可执行文件，部署简单
- 不需要运行时环境（JVM），性能更好
- 交叉编译简单：`GOOS=linux GOARCH=amd64 go build`

---

## ⚠️ 易踩坑说明

### 1. 短变量声明的作用域
```go
// ❌ 错误：短变量声明不能在包级别使用
name := "Go"  // 编译错误

// ✅ 正确：包级别必须用 var
var name = "Go"
```

### 2. 变量未使用会编译失败
```go
// ❌ Go 不允许未使用的变量
var unused int = 10  // 编译错误

// ✅ 使用下划线忽略
_ = unused
```

### 3. 类型转换必须显式
```go
// ❌ Go 不允许隐式类型转换
var i int = 10
var f float64 = i  // 编译错误

// ✅ 必须显式转换
var f float64 = float64(i)
```

### 4. 字符串不可变
```go
s := "Hello"
// s[0] = 'h'  // ❌ 编译错误，字符串不可变
s = "hello"    // ✅ 可以重新赋值
```

---

## 🔍 Java 工程师常见误区

### 误区 1：认为 Go 有类
- **错误认知**：Go 有类，像 Java 一样
- **正确理解**：Go 没有类，只有结构体（struct）和方法（method）

### 误区 2：认为 Go 的字符串是引用类型
- **错误认知**：字符串赋值是引用传递
- **正确理解**：字符串是值类型，但底层实现有优化（类似 Java 的字符串池）

### 误区 3：认为 Go 需要 JVM 类似的运行时
- **错误认知**：Go 程序需要运行时环境
- **正确理解**：Go 编译成机器码，直接运行，不需要虚拟机

### 误区 4：认为 Go 的类型系统像 Java
- **错误认知**：Go 有继承、多态等 OOP 特性
- **正确理解**：Go 通过接口（interface）实现多态，没有继承

---

## 📝 练习题

请查看 `exercise/` 目录下的练习题。

---

## 🚀 下一步

完成本章学习后，继续学习：
- **第二章**：控制流（if/for/switch/defer）
- **第三章**：函数与错误处理
