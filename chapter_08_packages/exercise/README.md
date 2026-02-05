# Chapter 08 练习题

## 练习 1: 简单的包导入和使用 ⭐

### 题目描述

创建一个简单的计算器程序，练习包的导入和使用。

### 要求

1. 创建一个 `mathutil` 包，包含以下函数：
   - `Add(a, b int) int` - 加法
   - `Subtract(a, b int) int` - 减法
   - `Multiply(a, b int) int` - 乘法
   - `Divide(a, b int) (int, error)` - 除法（需要处理除零错误）

2. 在 `main.go` 中导入 `mathutil` 包并调用这些函数

3. 输出格式示例：
   ```
   5 + 3 = 8
   5 - 3 = 2
   5 * 3 = 15
   10 / 2 = 5
   10 / 0 = error: division by zero
   ```

### 提示

- 需要在 `exercise/exec_01/` 目录下创建 `mathutil` 包
- `mathutil` 包需要在单独的目录中，不能与 `main.go` 同目录
- 使用 `fmt.Errorf("division by zero")` 创建错误

### 学习目标

- 掌握包的创建和声明
- 掌握包的导入和使用
- 理解导出函数的命名规则

---

## 练习 2: go.mod 的使用 ⭐⭐

### 题目描述

创建一个使用 Go Modules 的简单项目，练习依赖管理。

### 要求

1. 使用 `go mod init` 初始化模块

2. 创建一个 `config` 包，提供配置管理功能：
   - `Load() (*Config, error)` - 加载配置
   - `GetString(key string) string` - 获取字符串值
   - `GetInt(key string) int` - 获取整数值
   - `GetBool(key string) bool` - 获取布尔值

3. 使用 `os.Getenv` 从环境变量读取配置

4. 在 `main.go` 中测试配置读取

### 提示

- 使用 `os.Getenv("KEY")` 读取环境变量
- 配置结构体可以用 map 存储键值对
- 设置默认值：`os.Getenv("KEY")` 返回空字符串时使用默认值

### 学习目标

- 掌握 go.mod 的初始化
- 理解模块路径的概念
- 掌握基本的配置管理模式

---

## 练习 3: internal 目录的使用 ⭐⭐

### 题目描述

创建一个使用 `internal` 目录的项目，理解包级别的访问控制。

### 要求

1. 创建以下目录结构：
   ```
   exercise/exec_03/
   ├── main.go
   ├── internal/
   │   └── database/
   │       └── db.go
   └── public/
       └── client/
           └── client.go
   ```

2. 在 `internal/database/db.go` 中创建：
   - `Database` 结构体（私有字段）
   - `Connect() (*Database, error)` - 连接数据库（模拟）
   - `Query(sql string) ([]string, error)` - 执行查询（模拟）
   - `Close()` - 关闭连接

3. 在 `public/client/client.go` 中创建：
   - `Client` 结构体
   - `NewClient(db *database.Database) *Client` - 创建客户端
   - `GetUser(id string) (string, error)` - 获取用户（使用 db.Query）

4. 在 `main.go` 中使用这些包

### 提示

- `internal/database` 包只能被 `main.go` 导入（因为在 internal 的父目录）
- `public/client` 不能直接导入 `internal/database`，需要通过构造函数传入
- 使用字符串切片模拟查询结果

### 学习目标

- 理解 internal 目录的保护机制
- 掌握包之间的依赖关系
- 理解依赖注入模式

---

## 练习 4: 可见性控制练习 ⭐⭐⭐

### 题目描述

创建一个银行账户包，练习可见性控制，确保数据安全。

### 要求

1. 创建 `bank` 包，包含：

2. `Account` 结构体：
   - 公开字段：`ID`, `Owner`
   - 私有字段：`balance`

3. 实现以下方法：
   - `NewAccount(id, owner string, initialBalance float64) *Account` - 创建账户
   - `Deposit(amount float64) error` - 存款（金额必须 > 0）
   - `Withdraw(amount float64) error` - 取款（金额必须 > 0 且余额足够）
   - `Balance() float64` - 查询余额
   - `Transfer(to *Account, amount float64) error` - 转账

4. 在 `main.go` 中创建多个账户并测试转账

### 提示

- 使用 `errors.New("insufficient balance")` 创建错误
- 余额检查：`if amount > a.balance { return ... }`
- 转账是两个原子操作：一个账户取款，另一个账户存款

### 学习目标

- 掌握导出/不导出的控制
- 理解封装的重要性
- 练习错误处理

---

## 练习 5: 综合包管理练习 ⭐⭐⭐

### 题目描述

创建一个简单的日志库，综合运用包管理和可见性控制。

### 要求

1. 创建以下包结构：
   ```
   exercise/exec_05/
   ├── main.go
   ├── logger/
   │   ├── logger.go
   │   ├── format.go
   │   └── level.go
   └── internal/
       └── output/
           └── writer.go
   ```

2. `logger/logger.go`:
   - `Logger` 结构体
   - `New(level Level) *Logger` - 创建日志器
   - `Debug(msg string)`, `Info(msg string)`, `Warn(msg string)`, `Error(msg string)`
   - `SetOutput(w io.Writer)` - 设置输出

3. `logger/level.go`:
   - `Level` 类型（int 常量）
   - `DebugLevel`, `InfoLevel`, `WarnLevel`, `ErrorLevel`

4. `logger/format.go`:
   - `Format(level Level, msg string) string` - 格式化日志

5. `internal/output/writer.go`:
   - `Write(msg string) error` - 写入日志（实际调用 io.Writer）
   - 使用 sync.Mutex 保证并发安全

6. 在 `main.go` 中创建日志器并测试

### 提示

- 使用 `sync.Mutex` 保护共享的 `io.Writer`
- 日志格式示例：`[2024-01-15 10:30:00] [INFO] message`
- 使用 `time.Now().Format("2006-01-02 15:04:05")` 格式化时间
- 需要导入 `io` 包

### 学习目标

- 综合运用包管理知识
- 掌握多包协同工作
- 理解 internal 在项目中的实际应用
- 练习并发安全的包设计

---

## 提交说明

请将完成的练习代码提交到对应目录：

- 练习 1: `exercise/exec_01/main.go` 和 `mathutil/` 目录
- 练习 2: `exercise/exec_02/main.go`, `config/` 目录和 `go.mod`
- 练习 3: `exercise/exec_03/main.go`, `internal/` 和 `public/` 目录
- 练习 4: `exercise/exec_04/main.go` 和 `bank/` 目录
- 练习 5: `exercise/exec_05/main.go`, `logger/` 和 `internal/` 目录

确保所有代码可以编译运行：
```bash
cd exercise/exec_01
go run main.go
```
