# 第二章：控制流程

## 📚 学习目标

通过本章学习，你将能够：

1. 理解 Go 的控制流程语法及其设计哲学
2. 掌握 `if` 语句的特点（无括号、支持初始化语句）
3. 理解 `for` 是 Go 唯一的循环结构
4. 掌握 `switch` 的多种用法（表达式 switch、类型 switch）
5. 了解 `goto` 的存在但不推荐使用的原因
6. 理解 Go 控制流程与 Java 的本质差异

---

## 🎯 核心概念

### 1. Go 控制流程的设计哲学

Go 的控制流程设计体现了以下原则：

- **简洁性**：减少语法噪音（如 `if` 不需要括号）
- **明确性**：一个概念一种写法（`for` 是唯一循环）
- **实用性**：支持初始化语句，减少作用域污染

**与 Java 对比：**

| 特性 | Java | Go |
|------|------|-----|
| 条件语句 | `if`, `switch` | `if`, `switch` |
| 循环结构 | `for`, `while`, `do-while`, `for-each` | `for`（唯一） |
| 条件括号 | 必须 | 不需要 |
| 初始化语句 | 不支持 | 支持（`if init; condition {}`） |
| `switch` 默认行为 | 需要 `break` | 自动 `break` |

---

### 2. if 条件语句

#### 基本语法

```go
// Go 的 if 不需要括号
if x > 0 {
    fmt.Println("正数")
}
```

**与 Java 对比：**
```java
// Java 必须使用括号
if (x > 0) {
    System.out.println("正数");
}
```

#### Go 的特色：初始化语句

Go 的 `if` 支持在条件前执行初始化语句，这减少了作用域污染：

```go
// ✅ Go：初始化语句 + 条件判断
if err := doSomething(); err != nil {
    return err  // err 只在 if 块内有效
}

// ❌ Java：必须在外部声明
// Error err = doSomething();
// if (err != null) {
//     return err;
// }
// err 在整个函数作用域内都可见
```

**设计哲学：**
- 减少变量作用域，提高代码安全性
- 避免变量名冲突
- 让代码更紧凑

---

### 3. for 循环（Go 唯一的循环结构）

Go 只有 `for` 一种循环结构，但可以通过不同写法实现所有循环需求。

#### 方式一：传统三段式（类似 Java 的 for）

```go
for i := 0; i < 10; i++ {
    fmt.Println(i)
}
```

#### 方式二：类似 while（条件循环）

```go
i := 0
for i < 10 {
    fmt.Println(i)
    i++
}
```

#### 方式三：无限循环（类似 while(true)）

```go
for {
    // 无限循环
    if shouldBreak {
        break
    }
}
```

#### 方式四：range 遍历（类似 Java 的 for-each）

```go
// 遍历切片
for index, value := range slice {
    fmt.Printf("索引: %d, 值: %v\n", index, value)
}

// 遍历 map
for key, value := range myMap {
    fmt.Printf("键: %s, 值: %v\n", key, value)
}
```

**与 Java 对比：**

| Java | Go |
|------|-----|
| `for (int i = 0; i < 10; i++)` | `for i := 0; i < 10; i++` |
| `while (condition)` | `for condition` |
| `for (;;)` | `for` |
| `for (String s : list)` | `for _, s := range list` |

**设计哲学：**
- **一个概念一种写法**：减少学习成本
- **灵活性**：`for` 可以表达所有循环需求
- **一致性**：所有循环都用 `for`，代码风格统一

---

### 4. switch 语句

Go 的 `switch` 比 Java 更强大，支持表达式 switch 和类型 switch。

#### 表达式 switch（类似 Java，但自动 break）

```go
switch score {
case 90, 91, 92, 93, 94, 95, 96, 97, 98, 99, 100:
    fmt.Println("优秀")
case 80, 81, 82, 83, 84, 85, 86, 87, 88, 89:
    fmt.Println("良好")
default:
    fmt.Println("一般")
}
```

**关键差异：**
- Go 的 `switch` **自动 break**，不需要显式写 `break`
- 如果需要 fallthrough，必须显式写 `fallthrough`
- 支持多值匹配（`case 1, 2, 3:`）

**与 Java 对比：**
```java
// Java：必须 break，否则会 fallthrough
switch (score) {
    case 100:
    System.out.println("优秀");
    break;  // 必须写
    case 90:
    System.out.println("良好");
    break;
}
```

#### 无表达式 switch（类似 if-else 链）

```go
switch {
case x > 100:
    fmt.Println("大于 100")
case x > 50:
    fmt.Println("大于 50")
default:
    fmt.Println("其他")
}
```

#### 类型 switch（Go 特有）

```go
var i interface{} = "hello"

switch v := i.(type) {
case int:
    fmt.Printf("整数: %d\n", v)
case string:
    fmt.Printf("字符串: %s\n", v)
default:
    fmt.Println("未知类型")
}
```

**设计哲学：**
- **默认安全**：自动 break 避免常见 bug
- **显式控制**：需要 fallthrough 时显式声明
- **类型安全**：类型 switch 在编译时检查

---

### 5. goto（介绍但不推荐）

Go 支持 `goto`，但**强烈不推荐**在生产代码中使用。

```go
// 示例：使用 goto 跳出嵌套循环
for i := 0; i < 10; i++ {
    for j := 0; j < 10; j++ {
        if i*j > 50 {
            goto outer  // 跳出外层循环
        }
    }
outer:  // 标签
    fmt.Println("跳出")
}
```

**为什么不推荐：**
- 降低代码可读性
- 难以追踪执行流程
- 现代编程实践不推荐使用

**替代方案：**
- 使用函数返回
- 使用标志变量
- 重构代码结构

---

## ⚠️ 易踩坑说明

### 1. if 的初始化语句作用域

```go
// ✅ 正确：err 只在 if 块内有效
if err := doSomething(); err != nil {
    return err
}
// err 在这里不可访问

// ❌ 错误：试图在外部访问
if err := doSomething(); err != nil {
    return err
}
fmt.Println(err)  // 编译错误：undefined: err
```

### 2. for range 的变量复用

```go
slice := []int{1, 2, 3}

// ⚠️ 注意：index 和 value 是复用的
for index, value := range slice {
    // 如果在这里使用闭包，要注意变量捕获问题
    go func() {
        fmt.Println(value)  // 可能打印的都是最后一个值
    }()
}

// ✅ 正确：显式传参
for index, value := range slice {
    go func(v int) {
        fmt.Println(v)  // 正确打印每个值
    }(value)
}
```

### 3. switch 的 fallthrough

```go
// Go 默认不 fallthrough
switch x {
case 1:
    fmt.Println("1")
    // 这里自动 break，不会继续执行 case 2
case 2:
    fmt.Println("2")
}

// 如果需要 fallthrough，必须显式声明
switch x {
case 1:
    fmt.Println("1")
    fallthrough  // 显式声明继续执行
case 2:
    fmt.Println("2")
}
```

---

## 🔍 Java 工程师常见误区

### 误区 1：认为 Go 有 while 循环

- **错误认知**：Go 有 `while` 关键字
- **正确理解**：Go 只有 `for`，用 `for condition` 实现 while 功能

### 误区 2：认为 switch 需要 break

- **错误认知**：Go 的 switch 像 Java 一样需要 break
- **正确理解**：Go 的 switch 自动 break，需要继续执行时用 `fallthrough`

### 误区 3：认为 if 必须用括号

- **错误认知**：Go 的 if 条件必须用括号包裹
- **正确理解**：Go 的 if 不需要括号，但初始化语句用分号分隔

### 误区 4：认为 range 遍历是语法糖

- **错误认知**：range 只是语法糖，底层还是索引遍历
- **正确理解**：range 是 Go 的一等公民，编译器会优化，性能与索引遍历相当

---

## 📝 练习题

请查看 `exercises/` 目录下的练习题。

---

## 🚀 下一步

完成本章学习后，继续学习：

- **第三章**：函数与执行模型（多返回值、defer）
- **第四章**：结构体与方法
