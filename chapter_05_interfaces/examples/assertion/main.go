package main

import "fmt"

func main() {
	fmt.Println("=== 类型断言示例 ===")

	demonstrateTypeAssertion()
	demonstrateTypeSwitch()
	demonstrateSafeAssertion()
}

// demonstrateTypeAssertion 演示类型断言
// 类型断言用于从接口值中提取具体类型
func demonstrateTypeAssertion() {
	fmt.Println("\n--- 类型断言 ---")

	var i interface{} = "hello"

	// 方式1：直接断言（可能 panic）
	s := i.(string)
	fmt.Printf("字符串: %s\n", s)

	// 方式2：安全断言（推荐）
	s2, ok := i.(string)
	if ok {
		fmt.Printf("安全断言成功: %s\n", s2)
	}

	// 断言失败
	i2, ok := i.(int)
	if !ok {
		fmt.Printf("断言失败: i 不是 int\n")
	} else {
		fmt.Printf("断言成功: %d\n", i2)
	}

	// 对比 Java：
	// if (obj instanceof String) {
	//     String s = (String) obj;
	// }
}

// demonstrateTypeSwitch 演示类型 switch
// 类型 switch 是类型断言的扩展，可以处理多种类型
func demonstrateTypeSwitch() {
	fmt.Println("\n--- 类型 switch ---")

	processValue(42)
	processValue("hello")
	processValue(true)
	processValue(3.14)
}

// processValue 处理不同类型的值
func processValue(v interface{}) {
	switch val := v.(type) {
	case int:
		fmt.Printf("整数: %d * 2 = %d\n", val, val*2)
	case string:
		fmt.Printf("字符串: %v 长度 = %d\n", val, len(val))
	case bool:
		fmt.Printf("布尔: %v 取反 = %v\n", val, !val)
	default:
		fmt.Printf("未知类型: %T\n", val)
	}
}

// demonstrateSafeAssertion 演示安全断言的实际应用
func demonstrateSafeAssertion() {
	fmt.Println("\n--- 安全断言应用 ---")

	// 实际应用：从接口中提取具体类型
	var w Writer = &File{name: "test.txt"}

	// 检查是否是 File 类型
	if file, ok := w.(*File); ok {
		fmt.Printf("是 File 类型: %s\n", file.name)
	}

	// 检查是否是 Buffer 类型
	if _, ok := w.(*Buffer); ok {
		fmt.Printf("是 Buffer 类型\n")
	} else {
		fmt.Println("不是 Buffer 类型")
	}

	// 实际应用：错误处理
	result, err := divide(10, 0)
	if err != nil {
		// 检查错误类型
		if divErr, ok := err.(*DivisionError); ok {
			fmt.Printf("除法错误: %s\n", divErr.Message)
		}
	} else {
		fmt.Printf("结果: %.2f\n", result)
	}
}

// DivisionError 自定义错误类型
type DivisionError struct {
	Message string
}

func (e *DivisionError) Error() string {
	return e.Message
}

// divide 除法运算
func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, &DivisionError{Message: "除数不能为0"}
	}
	return a / b, nil
}

type Writer interface {
	Write([]byte) (int, error)
}

type File struct {
	name string
}

func (f *File) Write(data []byte) (int, error) {
	fmt.Printf("写入文件 %s: %s\n", f.name, string(data))
	return len(data), nil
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
