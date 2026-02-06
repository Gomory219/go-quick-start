# Chapter 08 - 包与模块系统

## 📚 学习目标

- 理解 Go 的包规则和命名约定
- 掌握 `go.mod` 的初始化和依赖管理
- 了解 `internal` 目录的特殊作用
- 掌握 Go 的可见性控制机制
- 避免常见的包管理陷阱

---

## 🎯 核心概念

### 1. 包 (Package) 规则

Go 的包是代码组织的基本单元，类似于 Java 的 package，但有一些重要区别。

#### 1.1 包声明

```go
// 文件开头的第一行必须声明包名
package main

// 包名通常与所在目录名相同（小写，单数）
package utils

// package main 表示这是一个可执行程序的入口
package main
```

**重要规则：**

- 同一目录下的所有 `.go` 文件必须声明相同的包名
- 包名应该是小写的单个单词（如 `http`、`json`）
- 包名应该简洁，避免下划线或驼峰

#### 1.2 包的导入

```go
import "fmt"          // 标准库
import "encoding/json" // 标准库子包
import "github.com/gin-gonic/gin" // 第三方库

// 多导入写法
import (
    "fmt"
    "os"
    "strings"
)

// 导入别名
import (
    stdfmt "fmt"      // 给包起别名
    myapp "github.com/my/app"
)

// 只导入不使用（用于执行包的 init 函数）
import _ "database/sql"
```

**与 Java 对比：**

| Java | Go |
|------|-----|
| `package com.example.util;` | `package util` |
| `import com.example.util.Helper;` | `import "example.com/util"` |
| 逆向域名约定 | 模块路径约定 |
| `import static Math.*;` | 无静态导入，需完整调用 |

#### 1.3 包的使用

```go
package main

import (
    "fmt"
    "math"
)

func main() {
    // 使用 导入的包.导出的函数/变量/类型
    fmt.Println("Hello")      // 导出函数
    math.Pi                  // 导出常量
    math.Sin(math.Pi / 2)     // 导出函数
}
```

**注意：** 只有首字母大写的标识符才能被外部包访问。

---

### 2. go.mod - Go 模块管理

`go.mod` 是 Go Modules 的核心文件，类似于 Maven 的 `pom.xml` 或 Gradle 的 `build.gradle`。

#### 2.1 初始化模块

```bash
# 在项目根目录执行
go mod init example.com/myproject
```

生成的 `go.mod` 文件：

```go
module example.com/myproject

go 1.21
```

#### 2.2 go.mod 字段说明

```go
// module 声明模块路径，通常是仓库地址
module github.com/yourname/yourproject

// go 指定使用的 Go 版本
go 1.21

// require 声明直接依赖
require (
    github.com/gin-gonic/gin v1.9.1
    github.com/spf13/viper v1.16.0
)

// indirect 声明间接依赖（由工具自动维护）
require (
    github.com/bytedance/sonic v1.9.1 // indirect
)

// exclude 排除特定版本
exclude (
    github.com/bad/pkg v1.0.0
)

// replace 替换依赖（常用于本地开发）
replace (
    github.com/my/pkg => ../local-pkg
)
```

#### 2.3 常用命令

```bash
# 初始化模块
go mod init module-name

# 整理依赖（删除未使用的，下载缺失的）
go mod tidy

# 下载依赖到本地缓存
go mod download

# 验证依赖完整性
go mod verify

# 查看依赖图
go mod graph

# 将依赖复制到 vendor 目录
go mod vendor

# 为什么使用 `go mod tidy`？
# - 自动添加 import 语句中使用的新依赖
# - 移除不再使用的依赖
# - 确保依赖版本一致
```

#### 2.4 go.sum 文件

`go.sum` 是依赖的校验和文件，类似于 Maven 的 SHA-1 校验。它确保下载的依赖没有被篡改。

```
github.com/gin-gonic/gin v1.9.1 h1:3idCl6c/twOAtCd2bC+1R5w1f4j3gZc8x3DkE4g7...
github.com/gin-gonic/gin v1.9.1/go.mod h1:h/8BU8i52S7EdhCnBI...
```

**重要：** `go.sum` 不应手动编辑，由 Go 工具链自动维护。

---

### 3. internal 目录约定

Go 有一个特殊的目录命名约定：`internal`。这是一个语言级别的访问控制机制。

#### 3.1 internal 的作用

```
myproject/
├── internal/
│   └── secret/
│       └── secret.go  // 只能被 myproject 及其子包访问
├── cmd/
│   └── app/
│       └── main.go    // ✅ 可以访问 internal
└── pkg/
    └── public/
        └── utils.go   // ✅ 可以访问 internal
```

**规则：**
- `internal` 目录及其子目录的包，只能被其**父目录或父目录的子目录**导入
- 外部模块无法导入 `internal` 包
- 这是一种编译期强制执行的访问控制

#### 3.2 internal 使用场景

```go
// internal/auth/auth.go
package auth

// 外部无法导入，保证内部实现的安全性
type User struct {
    ID       string
    Username string
    password string // 小写，同包内访问
}

func Login(username, password string) (*User, error) {
    // 登录逻辑
    return &User{}, nil
}

func (u *User) Validate() bool {
    return u.password != ""
}
```

```go
// cmd/server/main.go
package main

import (
    "myproject/internal/auth" // ✅ 允许
)

func main() {
    user, err := auth.Login("admin", "123456")
}
```

```go
// external/app/main.go
package main

import (
    "myproject/internal/auth" // ❌ 编译错误：use of internal package
)

func main() {}
```

**与 Java 对比：**
- Java 使用 `private`、`protected`、`public` 关键字控制访问
- Go 使用 `internal` 目录约定 + 首字母大小写控制访问
- Go 没有包级别访问修饰符，只有标识符可见性

---

### 4. 可见性控制 (Visibility)

Go 的可见性控制非常简单：**首字母大小写决定可见性**。

#### 4.1 导出与不导出

```go
package mathutil

// 首字母大写 = 导出 (public)，其他包可以访问
const Pi = 3.14159

// 首字母小写 = 不导出 (private)，只能在当前包内使用
const maxPrecision = 100

// 导出类型
type Point struct {
    X, Y float64 // 首字母大写，导出字段
}

// 不导出类型
type point struct {
    X, Y float64
}

// 导出函数
func Add(a, b float64) float64 {
    return a + b
}

// 不导出函数
func normalize(x float64) float64 {
    if x < 0 {
        return -x
    }
    return x
}

// 导出方法
func (p *Point) Distance(other *Point) float64 {
    dx := p.X - other.X
    dy := p.Y - other.Y
    return math.Sqrt(dx*dx + dy*dy)
}
```

#### 4.2 访问权限表

| 标识符格式 | 可见性 | 谁能访问 |
|-----------|--------|---------|
| `Name` | 导出 | 任何包 |
| `name` | 不导出 | 仅本包 |
| `NAME` | 导出 | 任何包（全大写也是导出） |

#### 4.3 嵌套结构的可见性

```go
package main

type User struct {
    Name    string // 导出字段
    email   string // 不导出字段
    Address // 嵌入结构体
}

type Address struct {
    City    string // 导出
    zipCode string // 不导出
}
```

访问规则：
```go
u := User{}
u.Name = "John"          // ✅ 可访问
u.email = "a@b.c"        // ❌ 编译错误
u.Address.City = "Beijing" // ✅ 可访问
u.Address.zipCode = "100000" // ❌ 编译错误
```

---

## 🆚 与 Java 对比

### 包声明与导入

| 特性 | Java | Go |
|------|------|-----|
| 包声明位置 | 文件首行 `package com.example;` | 文件首行 `package example;` |
| 包命名约定 | 逆向域名 `com.company.project` | 简短名称 `project` |
| 同目录包要求 | 同一目录必须是同一包 | 同一目录必须是同一包 |
| 循环导入 | 编译错误 | 编译错误 |

### 依赖管理

| 特性 | Java | Go |
|------|------|-----|
| 配置文件 | `pom.xml` / `build.gradle` | `go.mod` |
| 版本规范 | 语义化版本 + 范围 | 语义化版本 + go.mod 规范 |
| 依赖仓库 | Maven Central | proxy.golang.org |
| 本地缓存 | `~/.m2/repository` | `$GOPATH/pkg/mod` |
| Vendor 支持 | Maven Shade Plugin | `go mod vendor` |

### 访问控制

| 特性 | Java | Go |
|------|------|-----|
| 关键字 | `public`、`protected`、`private` | 无关键字 |
| 包级别 | 默认 (包私有) | 全部首字母大写 |
| 成员级别 | 4个级别 | 2个级别（导出/不导出） |
| 包私有实现 | 默认无关键字 | `internal` 目录 |

---

## ⚠️ 易踩坑说明

### 坑 1：循环导入

```go
// ❌ 循环导入，编译错误
// a/a.go
package a
import "myproject/b"

func UseB() {
    b.DoSomething()
}

// b/b.go
package b
import "myproject/a"

func DoSomething() {
    a.UseA() // 循环了！
}
```

**✅ 正确做法：** 提取公共包或重构代码结构

```go
// ✅ 提取公共接口或类型到独立的包中
// common/types.go
package common
type Interface interface {
    Do()
}
```

### 坑 2：internal 跨层导入

```
project/
├── internal/
│   └── db/
│       └── db.go
├── cmd/
│   └── app/
│       └── main.go     ✅ 可以导入 internal/db
└── external/
    └── lib/
        └── util.go     ❌ 不能导入 internal/db
```

**解决方案：** 将需要在 external 中使用的代码移到 `pkg/` 目录。

### 坑 3：导入但未使用

```go
// ❌ 编译错误：imported and not used
package main

import (
    "fmt"
    "os" // 导入但未使用
)

func main() {
    fmt.Println("Hello")
}
```

**✅ 正确做法：** 删除未使用的导入，或使用 `_` 忽略（仅为了执行 init）

```go
import (
    "fmt"
    _ "image/jpeg" // 只为了注册 jpeg 解码器
)
```

### 坑 4：包名与目录名不一致

```bash
# 目录结构
myproject/
└── utils/
    └── helper.go

# ❌ 错误
// helper.go
package mathutil  // 声明为 mathutil，但目录是 utils

# ✅ 正确
// helper.go
package utils  // 与目录名一致
```

**注意：** 虽然技术上可以不一致，但强烈建议保持一致，避免混淆。

### 坑 5：go.sum 被误删或手动修改

```bash
# ❌ 不要手动编辑 go.sum
# go.sum 是由 go mod 命令自动生成的

# 如果 go.sum 出问题，执行：
go mod tidy
```

---

## 🔍 Java 工程师常见误区

### 误区 1：认为 Go 有 private 关键字

**错误理解：**
```go
// ❌ Go 没有 private 关键字
type User struct {
    private name string  // 编译错误！
}
```

**正确理解：**
```go
// ✅ 首字母小写就是私有
type User struct {
    name string  // 包内私有
}
```

### 误区 2：以为 package 声明可以跨目录

**错误理解：**
```
project/
└── mypkg/
    ├── file1.go  // package mypkg
    └── sub/
        └── file2.go  // 以为也可以 package mypkg
```

**正确理解：**
```
project/
└── mypkg/
    ├── file1.go  // package mypkg
    └── sub/
        └── file2.go  // 必须是 package sub 或不同的包
```

### 误区 3：认为 import 顺序不重要

**Go 有推荐的 import 顺序：**
1. 标准库
2. 第三方库
3. 本地模块

```go
import (
    // 1. 标准库
    "fmt"
    "os"
    "strings"

    // 2. 第三方库
    "github.com/gin-gonic/gin"
    "gorm.io/gorm"

    // 3. 本地模块
    "myproject/internal/auth"
    "myproject/pkg/utils"
)
```

### 误区 4：忽略 vendor 的使用场景

**Java：** Maven 将依赖打包到 jar 中是常见做法

**Go：** vendor 的使用场景有限
- 通常依赖代理下载
- vendor 主要用于离线环境或 CI/CD
- 不像 Java 那样将依赖打包到发布包中

---

## 📝 练习题

请前往 `exercise/` 目录完成练习：

- ⭐ **练习 1**：简单的包导入和使用
- ⭐⭐ **练习 2**：go.mod 的使用
- ⭐⭐ **练习 3**：internal 目录的使用
- ⭐⭐⭐ **练习 4**：可见性控制练习
- ⭐⭐⭐ **练习 5**：综合包管理练习

---

## 🚀 下一步

完成本章学习后，继续学习：

- **Chapter 09**：并发模型（Go 的核心竞争力）
- **Chapter 10**：IO 模型与标准库
- **Chapter 11**：综合实战项目
