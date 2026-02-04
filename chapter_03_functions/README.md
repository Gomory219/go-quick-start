# 第三章：函数与执行模型

## 📚 学习目标

通过本章学习，你将能够：

1. 理解 Go 函数的设计哲学（多返回值、命名返回值）
2. 掌握 Go 的错误处理模式（通过返回值，而非异常）
3. 理解 `defer` 的设计目的和使用场景
4. 掌握函数作为一等公民的使用方式
5. 理解 Go 函数与 Java 方法的本质差异

---

## 🎯 核心概念

### 1. Go 函数的设计哲学

Go 的函数设计体现了以下原则：

- **多返回值**：函数可以返回多个值，这是错误处理的基石
- **命名返回值**：提高代码可读性，减少临时变量
- **函数是一等公民**：可以作为参数、返回值、赋值给变量
- **简洁性**：没有方法重载，通过接口实现多态

**与 Java 对比：**

| 特性 | Java | Go |
|------|------|-----|
| 返回值数量 | 单个 | 多个 |
| 错误处理 | Exception | 返回值（error） |
| 方法重载 | 支持 | 不支持 |
| 函数式编程 | Stream API | 函数作为一等公民 |
| 延迟执行 | try-finally | defer |

---

### 2. 普通函数

#### 基本语法

```go
// 函数定义
func add(a int, b int) int {
    return a + b
}

// 类型简写（相同类型可以合并）
func add(a, b int) int {
    return a + b
}
```

**与 Java 对比：**
```java
// Java
public int add(int a, int b) {
    return a + b;
}
```

**关键差异：**
- Go 的类型在变量名后面
- 相同类型的参数可以合并类型声明
- 函数名首字母大小写控制可见性（大写=导出，小写=包内）

---

### 3. 多返回值（Go 的核心特性）

多返回值是 Go 错误处理的基础，也是与 Java 最大的差异之一。

```go
// 返回两个值：结果和错误
func divide(a, b float64) (float64, error) {
    if b == 0 {
        return 0, fmt.Errorf("除数不能为0")
    }
    return a / b, nil
}

// 使用
result, err := divide(10, 2)
if err != nil {
    // 处理错误
}
```

**与 Java 对比：**
```java
// Java：使用异常
public double divide(double a, double b) throws ArithmeticException {
    if (b == 0) {
        throw new ArithmeticException("除数不能为0");
    }
    return a / b;
}

// 使用
try {
    double result = divide(10, 2);
} catch (ArithmeticException e) {
    // 处理错误
}
```

**设计哲学：**
- **错误是值，不是异常**：错误处理是显式的，不会被忽略
- **性能考虑**：返回值比异常机制性能更好
- **代码清晰**：错误处理路径明确可见

---

### 4. 命名返回值

命名返回值让代码更清晰，同时支持裸返回（bare return）。

```go
// 命名返回值
func calculate(x, y int) (sum int, product int) {
    sum = x + y        // 直接赋值，不需要声明
    product = x * y
    return              // 裸返回，自动返回 sum 和 product
}

// 等价写法
func calculate(x, y int) (sum int, product int) {
    return x + y, x * y
}
```

**使用场景：**
- 提高可读性：返回值有名字，意图更清晰
- defer 中使用：可以在 defer 中修改返回值
- 长函数中：减少临时变量

**⚠️ 注意：**
- 命名返回值会被初始化为零值
- 裸返回可能降低可读性，谨慎使用

---

### 5. defer（延迟执行）

`defer` 是 Go 的特色功能，用于资源释放和清理工作。

#### 基本用法

```go
func readFile(filename string) error {
    file, err := os.Open(filename)
    if err != nil {
        return err
    }
    defer file.Close()  // 延迟执行，函数返回前执行
    
    // 使用 file...
    return nil
}
```

**执行顺序：**
```go
func demonstrate() {
    defer fmt.Println("1")
    defer fmt.Println("2")
    fmt.Println("3")
}
// 输出：3, 2, 1（LIFO：后进先出）
```

**与 Java 对比：**
```java
// Java：try-finally
FileInputStream file = null;
try {
    file = new FileInputStream(filename);
    // 使用 file...
} finally {
    if (file != null) {
        file.close();
    }
}
```

**defer 的优势：**
- **简洁性**：资源释放紧跟在获取之后
- **安全性**：即使发生 panic 也会执行
- **可读性**：清理代码和获取代码在一起

**常见使用场景：**
- 文件关闭
- 锁释放
- 连接关闭
- 恢复 panic

---

### 6. 函数作为一等公民

Go 的函数可以作为参数、返回值、赋值给变量。

```go
// 函数类型
type Operation func(int, int) int

// 函数作为参数
func calculate(a, b int, op Operation) int {
    return op(a, b)
}

// 函数作为返回值
func getOperation(opType string) Operation {
    switch opType {
    case "add":
        return func(a, b int) int { return a + b }
    case "multiply":
        return func(a, b int) int { return a * b }
    }
    return nil
}
```

**与 Java 对比：**
```java
// Java：使用函数式接口
@FunctionalInterface
interface Operation {
    int apply(int a, int b);
}

int calculate(int a, int b, Operation op) {
    return op.apply(a, b);
}
```

---

## ⚠️ 易踩坑说明

### 1. defer 的执行时机

```go
// ⚠️ 注意：defer 的参数在声明时求值
func wrong() {
    i := 0
    defer fmt.Println(i)  // i 的值是 0，不是 1
    i = 1
}

// ✅ 正确：使用闭包
func correct() {
    i := 0
    defer func() {
        fmt.Println(i)  // 闭包捕获，值是 1
    }()
    i = 1
}
```

### 2. 命名返回值的陷阱

```go
// ⚠️ 注意：命名返回值会被初始化为零值
func wrong() (result int) {
    defer func() {
        result++  // 修改返回值
    }()
    return 0  // 返回 0，但 defer 会修改为 1
}

// 实际返回：1（不是 0）
```

### 3. 多返回值的忽略

```go
// ⚠️ 注意：必须处理所有返回值（或显式忽略）
result, err := divide(10, 2)  // ✅ 正确

result, _ := divide(10, 2)  // ✅ 显式忽略错误

result := divide(10, 2)  // ❌ 编译错误：需要两个返回值
```

---

## 🔍 Java 工程师常见误区

### 误区 1：认为错误应该用异常处理

- **错误认知**：Go 的错误应该用 panic/recover 处理
- **正确理解**：Go 的错误是值，通过返回值处理，panic 只用于不可恢复的错误

### 误区 2：认为 defer 是 finally

- **错误认知**：defer 就是 Java 的 finally
- **正确理解**：defer 是延迟执行，执行顺序是 LIFO，且可以修改返回值

### 误区 3：认为函数重载是必须的

- **错误认知**：Go 应该有方法重载
- **正确理解**：Go 没有重载，通过接口和类型推断实现多态

---

## 📝 练习题

请查看 `exercises/` 目录下的练习题。

---

## 🚀 下一步

完成本章学习后，继续学习：

- **第四章**：结构体与方法
- **第五章**：接口与抽象能力
