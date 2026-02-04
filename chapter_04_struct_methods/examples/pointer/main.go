package main

import "fmt"

func main() {
	fmt.Println("=== 值接收者 vs 指针接收者 ===")

	demonstratePerformance()
	demonstrateModification()
	demonstrateNilReceiver()
	demonstrateInterface()
}

// demonstratePerformance 演示性能差异
// 大结构体应该使用指针接收者
func demonstratePerformance() {
	fmt.Println("\n--- 性能考虑 ---")

	large := LargeStruct{Data: [1000]int{}}

	// 值接收者：会复制整个结构体（1000 个 int = 8000 字节）
	large.ProcessByValue()
	fmt.Println("值接收者调用完成")

	// 指针接收者：只传递指针（8 字节）
	large.ProcessByPointer()
	fmt.Println("指针接收者调用完成")
}

// LargeStruct 大结构体
type LargeStruct struct {
	Data [1000]int
}

// ProcessByValue 值接收者（性能差）
func (s LargeStruct) ProcessByValue() {
	// 调用时会复制整个结构体
	fmt.Printf("  处理数据长度: %d\n", len(s.Data))
}

// ProcessByPointer 指针接收者（性能好）
func (s *LargeStruct) ProcessByPointer() {
	// 只传递指针
	fmt.Printf("  处理数据长度: %d\n", len(s.Data))
}

// demonstrateModification 演示修改行为差异
func demonstrateModification() {
	fmt.Println("\n--- 修改行为差异 ---")

	// 值接收者：无法修改原值
	counter1 := Counter{value: 10}
	counter1.IncrementValue()
	fmt.Printf("值接收者: %d (原值未变)\n", counter1.value)

	// 指针接收者：可以修改原值
	counter2 := Counter{value: 10}
	counter2.IncrementPointer()
	fmt.Printf("指针接收者: %d (原值已变)\n", counter2.value)
}

// Counter 计数器
type Counter struct {
	value int
}

// IncrementValue 值接收者（无法修改）
func (c Counter) IncrementValue() {
	c.value++  // 只修改副本
}

// IncrementPointer 指针接收者（可以修改）
func (c *Counter) IncrementPointer() {
	c.value++  // 修改原值
}

// demonstrateNilReceiver 演示 nil 指针接收者
// ⚠️ 注意：nil 指针可以调用方法，但访问字段会 panic
func demonstrateNilReceiver() {
	fmt.Println("\n--- nil 指针接收者 ---")

	var counter *Counter = nil

	// ✅ 可以调用方法（如果方法不访问字段）
	counter.SafeIncrement()

	// ❌ 会 panic（如果方法访问字段）
	// counter.IncrementPointer()  // panic: nil pointer dereference
}

// SafeIncrement 安全的方法（检查 nil）
func (c *Counter) SafeIncrement() {
	if c == nil {
		fmt.Println("  counter 是 nil，跳过")
		return
	}
	c.value++
}

// demonstrateInterface 演示接口实现
// ⚠️ 注意：值接收者和指针接收者的方法集不同
func demonstrateInterface() {
	fmt.Println("\n--- 接口实现 ---")

	var w Writer

	// 指针类型实现接口
	file := &File{name: "test.txt"}
	w = file
	w.Write([]byte("hello"))

	// 值类型不实现接口（通常）
	// var file2 File
	// w = file2  // ❌ 编译错误：File 没有实现 Writer
}

// Writer 接口
type Writer interface {
	Write([]byte) (int, error)
}

// File 文件结构体
type File struct {
	name string
}

// Write 实现 Writer 接口（指针接收者）
func (f *File) Write(data []byte) (int, error) {
	fmt.Printf("  写入文件 %s: %s\n", f.name, string(data))
	return len(data), nil
}
