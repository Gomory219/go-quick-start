package main

import "fmt"

// 练习5：综合应用

// 题目描述：
// 实现一个简单的"购物车"系统。
// 要求：
// 1. 定义 Item 结构体（Name string, Price float64, Quantity int）
// 2. 定义 ShoppingCart 结构体（Items []Item）
// 3. 实现 AddItem(item Item) 方法
// 4. 实现 RemoveItem(name string) error 方法
// 5. 实现 Total() float64 方法（计算总价）
// 6. 实现 Clear() 方法（清空购物车）
// 7. 思考：哪些方法用值接收者，哪些用指针接收者？

// TODO: 定义 Item 结构体
type Item struct {
	// 在这里定义字段
	Name     string
	Price    float64
	Quantity int
}

// TODO: 定义 ShoppingCart 结构体
type ShoppingCart struct {
	// 在这里定义字段
	Items []Item
}

// TODO: 实现 AddItem 方法
func (sc *ShoppingCart) AddItem(item Item) {
	// 在这里实现
	// 提示：如果商品已存在，增加数量；否则添加新商品
	sc.Items = append(sc.Items, item)
}

// TODO: 实现 RemoveItem 方法
func (sc *ShoppingCart) RemoveItem(name string) error {
	// 在这里实现
	// 提示：查找商品，如果不存在返回错误
	result := sc.Items[:0]
	flag := true
	for _, value := range sc.Items {
		if value.Name != name {
			result = append(result, value)
		} else {
			flag = false
		}
	}
	sc.Items = result
	if flag {
		return fmt.Errorf("未找到该商品")
	}
	return nil
}

// TODO: 实现 Total 方法
func (sc ShoppingCart) Total() float64 {
	// 在这里实现
	// 提示：遍历 Items，计算总价 = price * quantity
	var total float64
	for _, value := range sc.Items {
		total += value.Price * float64(value.Quantity)
	}
	return total
}

// TODO: 实现 Clear 方法
func (sc *ShoppingCart) Clear() {
	// 在这里实现
	sc.Items = []Item{}
}

func main() {
	fmt.Println("=== 练习5：综合应用 ===")

	cart := &ShoppingCart{}

	cart.AddItem(Item{Name: "苹果", Price: 5.0, Quantity: 2})
	cart.AddItem(Item{Name: "香蕉", Price: 3.0, Quantity: 3})
	cart.AddItem(Item{Name: "苹果", Price: 5.0, Quantity: 1}) // 增加数量

	fmt.Printf("购物车总价: ¥%.2f\n", cart.Total())

	err := cart.RemoveItem("香蕉")
	if err != nil {
		fmt.Printf("移除失败: %v\n", err)
	} else {
		fmt.Printf("移除香蕉后总价: ¥%.2f\n", cart.Total())
	}

	cart.Clear()
	fmt.Printf("清空后总价: ¥%.2f\n", cart.Total())
}
