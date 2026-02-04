# 第一章练习题

本章练习题旨在帮助你巩固 Go 的基础语法和项目结构知识。

## 📋 练习题列表

### 练习1：变量声明与类型推断
**难度：** ⭐ 简单

**题目描述：**
编写一个程序，演示 Go 中变量的多种声明方式，并输出变量的类型和值。

**要求：**
1. 使用 `var` 关键字声明一个字符串变量 `name`，值为 "Go"
2. 使用类型推断声明一个整数变量 `age`，值为 25
3. 使用短变量声明声明一个布尔变量 `isActive`，值为 true
4. 使用批量声明方式声明三个变量：`x`, `y`, `z`（类型分别为 int, float64, string）
5. 输出所有变量的类型和值

**输入示例：**
无

**输出示例：**
```
变量 name: 类型=string, 值=Go
变量 age: 类型=int, 值=25
变量 isActive: 类型=bool, 值=true
变量 x: 类型=int, 值=0
变量 y: 类型=float64, 值=0
变量 z: 类型=string, 值=
```

**提示：**
- 使用 `fmt.Printf` 和 `%T` 格式化符输出类型
- 注意批量声明时变量的零值

---

### 练习2：常量与 iota
**难度：** ⭐⭐ 中等

**题目描述：**
使用 `iota` 创建一个表示 HTTP 状态码的常量组，并编写函数输出状态码的含义。

**要求：**
1. 使用 `iota` 定义以下 HTTP 状态码常量：
   - `StatusOK` = 200
   - `StatusBadRequest` = 400
   - `StatusUnauthorized` = 401
   - `StatusNotFound` = 404
   - `StatusInternalServerError` = 500
2. 创建一个函数 `getStatusMessage(code int) string`，根据状态码返回对应的消息
3. 在 `main` 函数中测试所有状态码

**输入示例：**
无

**输出示例：**
```
状态码 200: OK
状态码 400: Bad Request
状态码 401: Unauthorized
状态码 404: Not Found
状态码 500: Internal Server Error
```

**提示：**
- `iota` 从 0 开始，你需要计算偏移量
- 可以使用 `iota + 200` 这样的表达式
- 或者使用 `iota * 100` 然后加上偏移

---

### 练习3：类型转换
**难度：** ⭐⭐ 中等

**题目描述：**
编写一个程序，实现一个简单的计算器，能够处理字符串输入并转换为数值进行计算。

**要求：**
1. 定义两个字符串变量：`num1Str = "123"`, `num2Str = "456"`
2. 将字符串转换为整数
3. 计算两个数的和、差、积、商（整数除法）
4. 将结果转换回字符串并输出

**输入示例：**
无（使用硬编码的字符串）

**输出示例：**
```
数字1: 123
数字2: 456
和: 579
差: -333
积: 56088
商: 0
```

**提示：**
- 使用 `strconv.Atoi()` 进行字符串到整数的转换
- 使用 `strconv.Itoa()` 进行整数到字符串的转换
- 注意错误处理（虽然这里不会出错，但要养成好习惯）

---

### 练习4：项目结构组织
**难度：** ⭐⭐⭐ 稍有挑战

**题目描述：**
创建一个简单的项目结构，包含主程序和工具包，演示 Go 的包管理。

**要求：**
1. 在 `exercise/exercise04_project_structure/` 目录下创建项目
2. 创建 `main.go` 作为入口文件
3. 创建 `calculator/` 子目录，包含 `calculator.go` 文件
4. 在 `calculator` 包中实现以下函数：
   - `Add(a, b int) int` - 加法
   - `Subtract(a, b int) int` - 减法
   - `Multiply(a, b int) int` - 乘法
   - `Divide(a, b int) (int, error)` - 除法（需要处理除零错误）
5. 在 `main.go` 中调用这些函数并输出结果

**输入示例：**
无（使用硬编码的测试数据）

**输出示例：**
```
=== 计算器演示 ===
10 + 5 = 15
10 - 5 = 5
10 * 5 = 50
10 / 5 = 2
10 / 0 = 错误: 除数不能为0
```

**提示：**
- 注意包的导入路径（基于 `go.mod` 的模块名）
- 函数名首字母大写表示导出（public）
- Go 的错误处理使用返回值，不是异常

---

### 练习5：综合应用 - 用户信息管理
**难度：** ⭐⭐⭐ 稍有挑战

**题目描述：**
创建一个简单的用户信息管理系统，综合运用变量、常量、类型转换等知识。

**要求：**
1. 定义用户状态常量（使用 `iota`）：
   - `UserStatusInactive` = 0
   - `UserStatusActive` = 1
   - `UserStatusSuspended` = 2
2. 创建一个函数 `createUser(name string, ageStr string, status int) (string, error)`
   - 将 `ageStr` 转换为整数
   - 验证年龄是否在 0-150 之间
   - 返回格式化的用户信息字符串
3. 在 `main` 函数中创建多个用户并输出

**输入示例：**
无（使用硬编码数据）

**输出示例：**
```
=== 用户信息管理 ===
用户: 张三, 年龄: 25, 状态: Active
用户: 李四, 年龄: 30, 状态: Active
用户: 王五, 年龄: 200, 状态: 错误: 年龄无效
用户: 赵六, 年龄: 18, 状态: Suspended
```

**提示：**
- 使用 `strconv.Atoi()` 转换字符串
- 使用 `fmt.Sprintf()` 格式化字符串
- 注意错误处理

---

## 💡 完成建议

1. **先理解题目要求**：仔细阅读每个题目的要求
2. **参考示例代码**：查看 `example/` 目录下的示例代码
3. **独立完成**：尽量不查看答案，先自己实现
4. **测试运行**：使用 `go run` 测试你的代码
5. **代码规范**：注意 Go 的代码风格（使用 `go fmt` 格式化）

## 📝 提交方式

完成练习后，将代码保存在对应的目录中：
- 练习1: `exercise/exercise01_variables/main.go`
- 练习2: `exercise/exercise02_constants/main.go`
- 练习3: `exercise/exercise03_conversion/main.go`
- 练习4: `exercise/exercise04_project_structure/`
- 练习5: `exercise/exercise05_user_management/main.go`

## 🎯 学习目标

完成这些练习后，你应该能够：
- ✅ 熟练使用 Go 的变量声明方式
- ✅ 理解常量、iota 的使用场景
- ✅ 掌握类型转换的方法
- ✅ 理解 Go 的包结构和导入机制
- ✅ 具备编写简单 Go 程序的能力
