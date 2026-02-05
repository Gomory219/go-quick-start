package main

import "fmt"

// 练习1：结构体定义

// 题目描述：
// 定义一个表示"图书"的结构体，包含以下字段：
// - Title (string)：书名
// - Author (string)：作者
// - Pages (int)：页数
// - Price (float64)：价格
// 要求：
// 1. 定义 Book 结构体
// 2. 编写工厂函数 NewBook(title, author string, pages int, price float64) *Book
// 3. 编写方法 String() string，返回格式化的字符串

// TODO: 定义 Book 结构体
type Book struct {
	// 在这里定义字段
	Title  string
	Author string
	Pages  int
	Price  float64
}

// TODO: 实现 NewBook 工厂函数
func NewBook(title, author string, pages int, price float64) *Book {
	// 在这里实现
	return &Book{
		Title:  title,
		Author: author,
		Pages:  pages,
		Price:  price,
	}
}

// TODO: 实现 String 方法
func (b *Book) String() string {
	// 在这里实现
	// 返回格式：书名 - 作者 (页数页, ¥价格)
	return fmt.Sprintf("%s - %s (%d页, ¥%.2f)", b.Title, b.Author, b.Pages, b.Price)
}

func main() {
	fmt.Println("=== 练习1：结构体定义 ===")

	book := NewBook("Go 语言实战", "作者名", 300, 59.99)
	fmt.Println(book.String())

	expected := "Go 语言实战 - 作者名 (300页, ¥59.99)"
	if book.String() == expected {
		fmt.Println("✅ 测试通过")
	} else {
		fmt.Printf("❌ 期望: %s\n", expected)
		fmt.Printf("   实际: %s\n", book.String())
	}
}
