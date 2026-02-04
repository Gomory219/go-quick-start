# 第六章：错误处理模型

## 📚 学习目标

通过本章学习，你将能够：

1. 理解 Go 错误处理的设计哲学（错误是值，不是异常）
2. 掌握 error 接口的使用方式
3. 理解错误创建、包装和检查的方法
4. 掌握 Go 错误处理与 Java 异常的本质差异
5. 理解何时使用 panic/recover

---

## 🎯 核心概念

### 1. Go 错误处理哲学

Go 的错误处理体现了以下原则：

- **错误是值**：错误通过返回值传递，不是异常
- **显式处理**：错误必须显式检查，不能被忽略
- **简洁性**：错误处理代码清晰可见
- **性能**：返回值比异常机制性能更好

**与 Java 对比：**

| 特性 | Java 异常 | Go 错误 |
|------|-----------|---------|
| 传递方式 | throw/catch | 返回值 |
| 是否必须处理 | 可选（编译警告） | 必须（编译检查） |
| 性能 | 较慢（栈展开） | 快（返回值） |
| 错误信息 | 堆栈跟踪 | 简单消息 |
| 恢复机制 | try-catch | panic-recover |

---

### 2. error 接口

Go 的错误通过 `error` 接口表示：

```go
type error interface {
    Error() string
}
```

**特点：**
- 任何实现了 `Error() string` 方法的类型都是错误
- 错误可以是 `nil`（表示成功）
- 错误应该描述"发生了什么"，而不是"为什么发生"

---

### 3. 错误创建

#### errors.New

```go
import "errors"

err := errors.New("文件不存在")
```

#### fmt.Errorf

```go
err := fmt.Errorf("用户 %s 不存在", username)
```

#### 自定义错误类型

```go
type NotFoundError struct {
    Resource string
    ID       int
}

func (e *NotFoundError) Error() string {
    return fmt.Sprintf("%s (ID: %d) 不存在", e.Resource, e.ID)
}
```

---

### 4. 错误包装（Error Wrapping）

Go 1.13+ 引入了错误包装机制，类似 Java 的异常链。

```go
// 包装错误
if err != nil {
    return fmt.Errorf("处理失败: %w", err)
}

// 检查错误
if errors.Is(err, ErrNotFound) {
    // 处理
}

// 类型断言
var notFoundErr *NotFoundError
if errors.As(err, &notFoundErr) {
    // 处理
}
```

---

### 5. panic 和 recover

`panic` 用于不可恢复的错误，`recover` 用于恢复。

```go
// panic：不可恢复的错误
if criticalError {
    panic("系统崩溃")
}

// recover：恢复 panic
defer func() {
    if r := recover(); r != nil {
        fmt.Println("恢复:", r)
    }
}()
```

**使用原则：**
- **panic**：只用于程序错误（bug），不应该用于业务错误
- **recover**：只在包边界使用，不应该用于常规错误处理

---

## ⚠️ 易踩坑说明

### 1. 忽略错误

```go
// ❌ 错误：忽略错误
result, _ := divide(10, 0)

// ✅ 正确：检查错误
result, err := divide(10, 0)
if err != nil {
    return err
}
```

### 2. 错误信息不够详细

```go
// ❌ 错误：信息不够
return errors.New("失败")

// ✅ 正确：包含上下文
return fmt.Errorf("解析用户 %d 失败: %w", userID, err)
```

### 3. 滥用 panic

```go
// ❌ 错误：业务错误用 panic
if userNotFound {
    panic("用户不存在")
}

// ✅ 正确：返回错误
if userNotFound {
    return errors.New("用户不存在")
}
```

---

## 🔍 Java 工程师常见误区

### 误区 1：认为错误应该用异常处理

- **错误认知**：Go 的错误应该用 panic/recover
- **正确理解**：Go 的错误是值，通过返回值处理

### 误区 2：忽略错误

- **错误认知**：错误可以忽略
- **正确理解**：Go 要求显式处理错误

### 误区 3：错误信息不包含上下文

- **错误认知**：错误消息简单即可
- **正确理解**：错误应该包含足够的上下文信息

---

## 📝 练习题

请查看 `exercises/` 目录下的练习题。

---

## 🚀 下一步

完成本章学习后，继续学习：

- **第七章**：集合与内存模型
- **第八章**：包与模块系统
