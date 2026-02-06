package main

import "fmt"

// 练习4：接口组合

// 题目描述：
// 使用接口组合实现一个"可读写关闭"的资源管理器。
// 要求：
// 1. 定义 Reader 接口（Read([]byte) (int, error)）
// 2. 定义 Writer 接口（Write([]byte) (int, error)）
// 3. 定义 Closer 接口（Close() error）
// 4. 组合成 ReadWriteCloser 接口
// 5. 实现 MemoryBuffer 结构体，实现所有接口

// TODO: 定义 Reader 接口
type Reader interface {
	// 在这里定义方法
	Read([]byte) (int, error)
}

// TODO: 定义 Writer 接口
type Writer interface {
	// 在这里定义方法
	Write([]byte) (int, error)
}

// TODO: 定义 Closer 接口
type Closer interface {
	// 在这里定义方法
	Close() error
}

// TODO: 组合 ReadWriteCloser 接口
type ReadWriteCloser interface {
	// 在这里组合 Reader, Writer, Closer
	Reader
	Writer
	Closer
}

// TODO: 定义 MemoryBuffer 结构体
type MemoryBuffer struct {
	// 在这里定义字段（使用 []byte 存储数据）
	Buffer []byte
}

// TODO: 实现 MemoryBuffer 的方法
func (m *MemoryBuffer) Read(data []byte) (int, error) {
	// 在这里实现
	// 提示：从内部缓冲区读取数据到 data
	copy(data, m.Buffer)
	return int(len(m.Buffer)), nil
}

func (m *MemoryBuffer) Write(data []byte) (int, error) {
	// 在这里实现
	// 提示：将 data 追加到内部缓冲区
	m.Buffer = append(m.Buffer, data...)
	return len(m.Buffer), nil
}

func (m *MemoryBuffer) Close() error {
	// 在这里实现
	// 提示：清空缓冲区
	m.Buffer = []byte{}
	return nil
}

func main() {
	fmt.Println("=== 练习4：接口组合 ===")

	buffer := &MemoryBuffer{}
	var rwc ReadWriteCloser = buffer

	// 写入数据
	data := []byte("Hello, Go!")
	n, _ := rwc.Write(data)
	fmt.Printf("写入 %d 字节\n", n)

	// 读取数据
	readData := make([]byte, 20)
	n, _ = rwc.Read(readData)
	fmt.Printf("读取 %d 字节: %s\n", n, string(readData[:n]))

	// 关闭
	rwc.Close()
	fmt.Println("缓冲区已关闭")
}
