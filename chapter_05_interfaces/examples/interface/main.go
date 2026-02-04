package main

import "fmt"

func main() {
	fmt.Println("=== 接口定义示例 ===")

	demonstrateBasicInterface()
	demonstrateInterfaceUsage()
	demonstrateMultipleImplementations()
}

// demonstrateBasicInterface 演示基本接口定义
// Go 的接口只定义方法签名，不包含实现
func demonstrateBasicInterface() {
	fmt.Println("\n--- 基本接口定义 ---")

	// 定义接口
	type Writer interface {
		Write([]byte) (int, error)
	}

	// 实现接口（隐式，不需要显式声明）
	type File struct {
		name string
	}

	func (f *File) Write(data []byte) (int, error) {
		fmt.Printf("写入文件 %s: %s\n", f.name, string(data))
		return len(data), nil
	}

	// 使用接口
	var w Writer = &File{name: "test.txt"}
	w.Write([]byte("Hello, Go!"))

	// 对比 Java：
	// interface Writer {
	//     int write(byte[] data);
	// }
	// class File implements Writer {
	//     @Override
	//     public int write(byte[] data) { ... }
	// }
}

// Writer 接口定义
type Writer interface {
	Write([]byte) (int, error)
}

// File 文件结构体（实现 Writer）
type File struct {
	name string
}

func (f *File) Write(data []byte) (int, error) {
	fmt.Printf("写入文件 %s: %s\n", f.name, string(data))
	return len(data), nil
}

// demonstrateInterfaceUsage 演示接口的使用
// 接口可以存储实现了接口的值
func demonstrateInterfaceUsage() {
	fmt.Println("\n--- 接口使用 ---")

	// 方式1：直接赋值
	var w Writer = &File{name: "output.txt"}
	w.Write([]byte("数据1"))

	// 方式2：作为函数参数
	writeData(&File{name: "log.txt"}, []byte("日志数据"))

	// 方式3：作为返回值
	writer := getWriter("buffer")
	writer.Write([]byte("缓冲数据"))
}

// writeData 接受接口作为参数
func writeData(w Writer, data []byte) {
	w.Write(data)
}

// getWriter 返回接口
func getWriter(writerType string) Writer {
	switch writerType {
	case "file":
		return &File{name: "default.txt"}
	case "buffer":
		return &Buffer{data: []byte{}}
	default:
		return nil
	}
}

// Buffer 缓冲区（也实现 Writer）
type Buffer struct {
	data []byte
}

func (b *Buffer) Write(data []byte) (int, error) {
	b.data = append(b.data, data...)
	fmt.Printf("写入缓冲区: %s\n", string(b.data))
	return len(data), nil
}

// demonstrateMultipleImplementations 演示多个类型实现同一接口
// Go 的接口是隐式实现的，任何有接口方法的类型都实现了接口
func demonstrateMultipleImplementations() {
	fmt.Println("\n--- 多实现 ---")

	writers := []Writer{
		&File{name: "file1.txt"},
		&Buffer{data: []byte{}},
		&NetworkWriter{address: "localhost:8080"},
	}

	for _, w := range writers {
		w.Write([]byte("统一接口调用"))
	}
}

// NetworkWriter 网络写入器（也实现 Writer）
type NetworkWriter struct {
	address string
}

func (n *NetworkWriter) Write(data []byte) (int, error) {
	fmt.Printf("发送到 %s: %s\n", n.address, string(data))
	return len(data), nil
}
