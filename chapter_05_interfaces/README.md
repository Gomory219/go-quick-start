# 第五章：接口与抽象能力（核心章节）

## 📚 学习目标

通过本章学习，你将能够：

1. 理解 Go 接口的设计哲学（隐式实现、鸭子类型）
2. 掌握接口的定义和使用方式
3. 理解类型断言（type assertion）的使用场景
4. 掌握面向接口编程的设计模式
5. 理解 Go 接口与 Java 接口的本质差异

---

## 🎯 核心概念

### 1. Go 接口的设计哲学

Go 的接口设计体现了"小而美"的哲学：

- **隐式实现**：不需要显式声明实现接口
- **鸭子类型**："如果它走起来像鸭子，叫起来像鸭子，那它就是鸭子"
- **接口隔离**：接口应该小而专一
- **组合接口**：通过组合小接口构建大接口

**与 Java 对比：**

| 特性 | Java 接口 | Go 接口 |
|------|-----------|---------|
| 实现方式 | 显式 implements | 隐式实现 |
| 方法数量 | 可以很多 | 通常很少（1-3个） |
| 默认方法 | 支持（Java 8+） | 不支持 |
| 字段 | 不支持 | 不支持 |
| 组合 | 继承多个接口 | 嵌入接口 |

---

### 2. 接口定义

#### 基本语法

```go
// 定义接口
type Writer interface {
    Write([]byte) (int, error)
}

// 实现接口（隐式）
type File struct {}
func (f *File) Write(data []byte) (int, error) {
    // ...
}
```

**关键特点：**
- 接口只定义方法签名，不包含实现
- 实现接口不需要显式声明
- 只要类型有接口的所有方法，就实现了接口

**与 Java 对比：**
```java
// Java：显式实现
interface Writer {
    int write(byte[] data);
}

class File implements Writer {
    @Override
    public int write(byte[] data) {
        // ...
    }
}
```

---

### 3. 隐式实现（Duck Typing）

Go 的接口实现是隐式的，这是 Go 最强大的特性之一。

```go
type Writer interface {
    Write([]byte) (int, error)
}

// 任何有 Write 方法的类型都实现了 Writer
type File struct {}
func (f *File) Write(data []byte) (int, error) { return 0, nil }

type Buffer struct {}
func (b *Buffer) Write(data []byte) (int, error) { return 0, nil }

// 都可以作为 Writer 使用
var w Writer = &File{}
var w2 Writer = &Buffer{}
```

**优势：**
- **解耦**：不需要修改已有代码就能实现接口
- **灵活**：可以为第三方库的类型实现接口
- **测试**：容易创建 mock 对象

---

### 4. 类型断言（Type Assertion）

类型断言用于从接口值中提取具体类型。

#### 基本用法

```go
var i interface{} = "hello"

// 方式1：安全断言（推荐）
s, ok := i.(string)
if ok {
    fmt.Println(s)
}

// 方式2：直接断言（可能 panic）
s := i.(string)
```

#### 类型 Switch

```go
switch v := i.(type) {
case int:
    fmt.Printf("整数: %d\n", v)
case string:
    fmt.Printf("字符串: %s\n", v)
default:
    fmt.Printf("未知类型\n")
}
```

---

### 5. 接口组合

Go 通过组合小接口构建大接口，这是 Go 接口设计的核心思想。

```go
// 小接口
type Reader interface {
    Read([]byte) (int, error)
}

type Writer interface {
    Write([]byte) (int, error)
}

// 组合接口
type ReadWriter interface {
    Reader
    Writer
}
```

**设计原则：**
- **接口应该小**：1-3 个方法
- **通过组合扩展**：不要定义大接口
- **面向接口编程**：依赖接口而非具体类型

---

### 6. 空接口（interface{}）

`interface{}` 是空接口，可以表示任何类型。

```go
// 空接口可以存储任何值
var i interface{} = 42
var s interface{} = "hello"
var b interface{} = true

// 实际应用：JSON 解析
var data interface{}
json.Unmarshal(bytes, &data)
```

**使用场景：**
- 需要处理未知类型
- JSON 解析
- 泛型（Go 1.18+ 前）

---

## ⚠️ 易踩坑说明

### 1. nil 接口值

```go
var w Writer  // nil 接口值
w.Write([]byte("hello"))  // ❌ panic: nil pointer

// ✅ 正确：检查 nil
if w != nil {
    w.Write([]byte("hello"))
}
```

### 2. 接口值的 nil

```go
var f *File = nil
var w Writer = f  // w 不是 nil！

if w != nil {
    w.Write([]byte("hello"))  // ❌ panic: nil pointer
}

// ✅ 正确：类型断言检查
if f, ok := w.(*File); ok && f != nil {
    f.Write([]byte("hello"))
}
```

### 3. 值接收者 vs 指针接收者

```go
type Writer interface {
    Write([]byte) (int, error)
}

// 值接收者：值类型和指针类型都实现接口
type A struct {}
func (a A) Write([]byte) (int, error) { return 0, nil }

// 指针接收者：只有指针类型实现接口
type B struct {}
func (b *B) Write([]byte) (int, error) { return 0, nil }

var w Writer
w = A{}      // ✅ 可以
w = &A{}     // ✅ 可以
w = &B{}     // ✅ 可以
w = B{}      // ❌ 编译错误
```

---

## 🔍 Java 工程师常见误区

### 误区 1：认为接口需要显式实现

- **错误认知**：Go 的接口需要 implements 关键字
- **正确理解**：Go 的接口是隐式实现的，只要类型有接口的所有方法即可

### 误区 2：定义大接口

- **错误认知**：接口应该包含所有方法
- **正确理解**：接口应该小，通过组合扩展

### 误区 3：认为接口是类型

- **错误认知**：接口是类型系统的一部分
- **正确理解**：接口是行为的抽象，不是类型

---

## 📝 练习题

请查看 `exercises/` 目录下的练习题。

---

## 🚀 下一步

完成本章学习后，继续学习：

- **第六章**：错误处理模型
- **第七章**：集合与内存模型
