# 第七章：集合与内存模型

## 📚 学习目标

通过本章学习，你将能够：

1. 理解 Go 的数组、切片（slice）和 map 的使用
2. 掌握切片的底层机制和扩容原理
3. 理解 nil vs empty 的区别
4. 掌握常见的内存陷阱和最佳实践
5. 理解 Go 集合与 Java Collection 的差异

---

## 🎯 核心概念

### 1. 数组（Array）

Go 的数组是值类型，长度固定。

```go
// 数组定义
var arr [5]int
arr := [5]int{1, 2, 3, 4, 5}
arr := [...]int{1, 2, 3}  // 长度推断
```

**特点：**
- 值类型：赋值会复制整个数组
- 长度固定：编译时确定
- 性能好：但不够灵活

**与 Java 对比：**
- Java 的数组是引用类型
- Go 的数组是值类型（复制）

---

### 2. 切片（Slice）

切片是 Go 最常用的集合类型，是数组的抽象。

```go
// 切片定义
var s []int
s := []int{1, 2, 3}
s := make([]int, 5)      // 长度5，容量5
s := make([]int, 5, 10)  // 长度5，容量10
```

**切片结构：**
- 指向底层数组的指针
- 长度（len）
- 容量（cap）

**关键操作：**
- `append`：追加元素（可能触发扩容）
- `copy`：复制切片
- `len`：获取长度
- `cap`：获取容量

---

### 3. Map

Map 是键值对集合，类似 Java 的 HashMap。

```go
// Map 定义
m := make(map[string]int)
m := map[string]int{
    "apple": 5,
    "banana": 3,
}

// 使用
value := m["apple"]
value, ok := m["apple"]  // 检查是否存在
delete(m, "apple")
```

**特点：**
- 引用类型
- 无序（遍历顺序随机）
- nil map 可以读取但不能写入

---

### 4. nil vs empty

这是 Go 的重要概念：

```go
var s []int        // nil slice
s := []int{}       // empty slice
s := make([]int, 0) // empty slice

// nil slice: len=0, cap=0, 可以 append
// empty slice: len=0, cap=0, 可以 append
// 区别：JSON 序列化时不同
```

---

## ⚠️ 易踩坑说明

### 1. 切片共享底层数组

```go
s1 := []int{1, 2, 3}
s2 := s1[1:3]  // s2 和 s1 共享底层数组
s2[0] = 99     // 修改 s2 会影响 s1
```

### 2. append 可能触发扩容

```go
s := make([]int, 0, 2)
s = append(s, 1, 2)  // 容量够，不扩容
s = append(s, 3)     // 容量不够，扩容，创建新数组
```

### 3. nil map 写入会 panic

```go
var m map[string]int
m["key"] = 1  // ❌ panic
```

---

## 📝 练习题

请查看 `exercises/` 目录下的练习题。

---

## 🚀 下一步

完成本章学习后，继续学习：

- **第八章**：包与模块系统
- **第九章**：并发模型
