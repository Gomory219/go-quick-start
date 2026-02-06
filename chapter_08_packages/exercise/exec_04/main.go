package main

import (
	"exercise/exec_04/bank"
	"fmt"
)

func main() {
	fmt.Print("=== 银行账户转账演示 ===\n\n")

	// 创建账户
	// 1. 账户 A：ID="A001", Owner="Alice", 余额=1000
	alice, err := bank.NewAccount("A001", "Alice", 1000)
	if err != nil {
		fmt.Printf("创建 Alice 账户失败: %v\n", err)
		return
	}

	// 2. 账户 B：ID="B001", Owner="Bob", 余额=500
	bob, err := bank.NewAccount("B001", "Bob", 500)
	if err != nil {
		fmt.Printf("创建 Bob 账户失败: %v\n", err)
		return
	}

	// 查询初始余额
	fmt.Printf("初始状态:\n")
	fmt.Printf("  %s 余额: %.2f\n", alice, alice.Balance())
	fmt.Printf("  %s 余额: %.2f\n\n", bob, bob.Balance())

	// Alice 转账 300 给 Bob
	fmt.Printf("Alice 转账 300 给 Bob...\n")
	err = alice.Transfer(bob, 300)
	if err != nil {
		fmt.Printf("  转账失败: %v\n", err)
	} else {
		fmt.Printf("  转账成功\n")
	}
	fmt.Printf("  %s 余额: %.2f\n", alice, alice.Balance())
	fmt.Printf("  %s 余额: %.2f\n\n", bob, bob.Balance())

	// 尝试 Alice 转账 1000 给 Bob（余额不足）
	fmt.Printf("Alice 尝试转账 1000 给 Bob (余额不足)...\n")
	err = alice.Transfer(bob, 1000)
	if err != nil {
		fmt.Printf("  转账失败: %v\n", err)
	} else {
		fmt.Printf("  转账成功\n")
	}
	fmt.Printf("  %s 余额: %.2f\n\n", alice, alice.Balance())

	// 尝试存款负数金额
	fmt.Printf("Alice 尝试存款 -100 (负数)...\n")
	err = alice.Deposit(-100)
	if err != nil {
		fmt.Printf("  存款失败: %v\n", err)
	} else {
		fmt.Printf("  存款成功\n")
	}
	fmt.Printf("  %s 余额: %.2f\n\n", alice, alice.Balance())

	// 尝试取款超过余额
	fmt.Printf("Alice 尝试取款 1000 (余额不足)...\n")
	err = alice.Withdraw(1000)
	if err != nil {
		fmt.Printf("  取款失败: %v\n", err)
	} else {
		fmt.Printf("  取款成功\n")
	}
	fmt.Printf("  %s 余额: %.2f\n\n", alice, alice.Balance())

	// 正常存款和取款演示
	fmt.Printf("Alice 正常存款 200...\n")
	alice.Deposit(200)
	fmt.Printf("  %s 余额: %.2f\n", alice, alice.Balance())

	fmt.Printf("\nAlice 正常取款 100...\n")
	alice.Withdraw(100)
	fmt.Printf("  %s 余额: %.2f\n\n", alice, alice.Balance())

	fmt.Println("=== 练习完成 ===")
}
