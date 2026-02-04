# 第四章：结构体与方法

## 📚 学习目标

通过本章学习，你将能够：

1. 理解 Go 的结构体（struct）与 Java 类的本质差异
2. 掌握方法的定义和接收者（receiver）的使用
3. 理解值接收者 vs 指针接收者的区别和选择原则
4. 掌握组合（composition）替代继承的设计模式
5. 理解 Go 的"组合优于继承"哲学

---

## 🎯 核心概念

### 1. Go 结构体 vs Java 类

Go 的结构体（struct）类似于 Java 的类，但有本质差异：

| 特性 | Java 类 | Go 结构体 |
|------|---------|-----------|
| 封装 | private/protected/public | 首字母大小写 |
| 继承 | extends | 不支持 |
| 多态 | 继承 + 重写 | 接口实现 |
| 方法 | 类内定义 | 包内定义 |
| 构造函数 | 同名方法 | 工厂函数 |
| 字段初始化 | 构造函数 | 字面量或工厂函数 |

**关键差异：**
- Go **没有类**，只有结构体
- Go **没有继承**，使用组合
- Go **没有构造函数**，使用工厂函数
- Go 的方法**不在结构体内**，而是包内函数

---

### 2. 结构体定义

#### 基本语法

```go
// 定义结构体
type User struct {
    ID    int
    Name  string
    Email string
}

// 使用
user := User{
    ID:    1,
    Name:  "Alice",
    Email: "alice@example.com",
}
```

**与 Java 对比：**
```java
// Java 类
public class User {
    private int id;
    private String name;
    private String email;
    
    // 构造函数、getter/setter...
}
```

**关键差异：**
- Go 的字段名首字母大写表示导出（public）
- Go 没有 getter/setter 的概念（直接访问）
- Go 使用字面量初始化，不需要构造函数

---

### 3. 方法（Method）

Go 的方法通过接收者（receiver）定义，方法不属于结构体，而是属于包。

#### 值接收者

```go
type Point struct {
    X, Y int
}

// 值接收者：接收者是值类型
func (p Point) Distance() float64 {
    return math.Sqrt(float64(p.X*p.X + p.Y*p.Y))
}

// 调用
point := Point{X: 3, Y: 4}
distance := point.Distance()
```

**特点：**
- 方法调用时**复制**结构体
- 方法内修改**不影响**原结构体
- 适合**小结构体**和**不可变操作**

#### 指针接收者

```go
// 指针接收者：接收者是指针类型
func (p *Point) Move(dx, dy int) {
    p.X += dx  // 修改原结构体
    p.Y += dy
}

// 调用
point := Point{X: 3, Y: 4}
point.Move(1, 1)  // Go 自动取地址
// point 现在是 {4, 5}
```

**特点：**
- 方法调用时**传递指针**（不复制）
- 方法内修改**影响**原结构体
- 适合**大结构体**和**可变操作**

**选择原则：**
- **值接收者**：小结构体、不可变操作、不需要修改原值
- **指针接收者**：大结构体、需要修改、实现接口时常用

---

### 4. 值接收者 vs 指针接收者

这是 Go 初学者最容易混淆的地方。

#### 性能考虑

```go
type LargeStruct struct {
    Data [1000]int
}

// ❌ 值接收者：会复制 1000 个 int（性能差）
func (s LargeStruct) Process() {
    // ...
}

// ✅ 指针接收者：只传递指针（性能好）
func (s *LargeStruct) Process() {
    // ...
}
```

#### 修改行为

```go
type Counter struct {
    value int
}

// 值接收者：修改不影响原值
func (c Counter) Increment() {
    c.value++  // 只修改副本
}

// 指针接收者：修改影响原值
func (c *Counter) Increment() {
    c.value++  // 修改原值
}
```

#### 接口实现

```go
type Writer interface {
    Write([]byte) (int, error)
}

// ⚠️ 注意：只有指针接收者实现了接口
func (f *File) Write(data []byte) (int, error) {
    // ...
}

// 值接收者不实现接口（通常）
func (f File) Write(data []byte) (int, error) {
    // 可以，但不常见
}
```

---

### 5. 组合替代继承

Go **没有继承**，使用**组合**（composition）实现代码复用。

#### Java 的继承方式

```java
// Java：使用继承
class Animal {
    String name;
    void speak() { }
}

class Dog extends Animal {
    @Override
    void speak() { System.out.println("Woof"); }
}
```

#### Go 的组合方式

```go
// Go：使用组合
type Animal struct {
    Name string
}

func (a Animal) Speak() {
    fmt.Println("...")
}

type Dog struct {
    Animal  // 嵌入（embedding）
}

func (d Dog) Speak() {
    fmt.Println("Woof")
}
```

**组合的优势：**
- **更灵活**：可以选择性组合
- **更清晰**：依赖关系明确
- **避免继承的陷阱**：如钻石继承问题

#### 嵌入（Embedding）

```go
type Engine struct {
    Power int
}

func (e Engine) Start() {
    fmt.Println("引擎启动")
}

type Car struct {
    Engine  // 嵌入：Car 可以直接调用 Engine 的方法
    Brand  string
}

// 使用
car := Car{Engine: Engine{Power: 100}, Brand: "Toyota"}
car.Start()  // 直接调用嵌入的 Engine.Start()
```

**嵌入的特点：**
- 嵌入的字段可以**直接访问**
- 嵌入的方法可以**直接调用**
- 类似继承，但**是组合**

---

## ⚠️ 易踩坑说明

### 1. 值接收者无法修改原值

```go
type Counter struct {
    value int
}

// ❌ 错误：值接收者无法修改原值
func (c Counter) Increment() {
    c.value++  // 只修改副本，原值不变
}

// ✅ 正确：使用指针接收者
func (c *Counter) Increment() {
    c.value++  // 修改原值
}
```

### 2. nil 指针接收者

```go
// ⚠️ 注意：nil 指针接收者可以调用方法
var counter *Counter = nil
counter.Increment()  // 可以调用，但会 panic（如果访问字段）

// ✅ 安全做法：检查 nil
func (c *Counter) SafeIncrement() {
    if c == nil {
        return
    }
    c.value++
}
```

### 3. 方法集（Method Set）

```go
// ⚠️ 注意：值类型和指针类型的方法集不同
type T struct {}

func (t T) ValueMethod() {}
func (t *T) PointerMethod() {}

var t T
var pt *T = &t

t.ValueMethod()      // ✅ 可以
t.PointerMethod()   // ✅ 可以（Go 自动取地址）
pt.ValueMethod()     // ✅ 可以（Go 自动解引用）
pt.PointerMethod()  // ✅ 可以
```

---

## 🔍 Java 工程师常见误区

### 误区 1：认为结构体就是类

- **错误认知**：Go 的结构体就是 Java 的类
- **正确理解**：结构体只有数据，方法是包内函数，没有继承和多态

### 误区 2：总是使用指针接收者

- **错误认知**：指针接收者总是更好
- **正确理解**：小结构体用值接收者，大结构体或需要修改时用指针接收者

### 误区 3：认为需要 getter/setter

- **错误认知**：字段应该私有，用 getter/setter 访问
- **正确理解**：Go 直接访问字段，需要封装时用方法

### 误区 4：试图用继承组织代码

- **错误认知**：应该用继承实现代码复用
- **正确理解**：Go 用组合，通过接口实现多态

---

## 📝 练习题

请查看 `exercises/` 目录下的练习题。

---

## 🚀 下一步

完成本章学习后，继续学习：

- **第五章**：接口与抽象能力（核心章节）
- **第六章**：错误处理模型
