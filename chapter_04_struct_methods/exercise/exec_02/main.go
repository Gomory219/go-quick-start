package main

import "fmt"

// 练习2：方法定义

// 题目描述：
// 定义一个"银行账户"结构体，包含余额字段。
// 要求：
// 1. 定义 Account 结构体（balance float64）
// 2. 实现 Deposit(amount float64) 方法（存款）
// 3. 实现 Withdraw(amount float64) error 方法（取款，余额不足返回错误）
// 4. 实现 Balance() float64 方法（查询余额）
// 5. 思考：这些方法应该用值接收者还是指针接收者？

// TODO: 定义 Account 结构体
type Account struct {
	// 在这里定义字段
	balance float64
}

// TODO: 实现 Deposit 方法
func (a *Account) Deposit(amount float64) {
	a.balance += amount
	// 在这里实现
}

// TODO: 实现 Withdraw 方法
func (a *Account) Withdraw(amount float64) error {
	// 在这里实现
	// 提示：余额不足返回 fmt.Errorf("余额不足")
	if a.balance < amount {
		return fmt.Errorf("余额不足")
	}
	a.balance -= amount
	return nil
}

// TODO: 实现 Balance 方法
func (a *Account) Balance() float64 {
	// 在这里实现
	return a.balance
}

func main() {
	fmt.Println("=== 练习2：方法定义 ===")

	account := &Account{}
	account.Deposit(100)
	fmt.Printf("存款 100 后余额: %.2f\n", account.Balance())

	err := account.Withdraw(50)
	if err != nil {
		fmt.Printf("取款失败: %v\n", err)
	} else {
		fmt.Printf("取款 50 后余额: %.2f\n", account.Balance())
	}

	err = account.Withdraw(100)
	if err != nil {
		fmt.Printf("取款失败: %v\n", err)
	} else {
		fmt.Printf("取款 100 后余额: %.2f\n", account.Balance())
	}
}
