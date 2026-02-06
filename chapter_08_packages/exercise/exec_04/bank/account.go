package bank

import (
	"errors"
)

// Account 表示银行账户
// 注意：只有首字母大写的标识符才能被外部包访问
type Account struct {
	ID      string  // 导出字段：账户ID
	Owner   string  // 导出字段：账户所有者
	balance float64 // 不导出字段：账户余额（包内私有）
}

// NewAccount 创建一个新的银行账户
func NewAccount(id, owner string, initialBalance float64) (*Account, error) {
	if initialBalance < 0 {
		return nil, errors.New("初始余额不能为负数")
	}
	return &Account{
		ID:      id,
		Owner:   owner,
		balance: initialBalance,
	}, nil
}

// Balance 获取账户余额
func (a *Account) Balance() float64 {
	return a.balance
}

// Deposit 存款到账户
func (a *Account) Deposit(amount float64) error {
	if amount <= 0 {
		return errors.New("存款金额必须大于0")
	}
	a.balance += amount
	return nil
}

// Withdraw 从账户取款
func (a *Account) Withdraw(amount float64) error {
	if amount <= 0 {
		return errors.New("取款金额必须大于0")
	}
	if amount > a.balance {
		return errors.New("余额不足")
	}
	a.balance -= amount
	return nil
}

// Transfer 从当前账户转账到目标账户
func (a *Account) Transfer(target *Account, amount float64) error {
	if target == nil {
		return errors.New("目标账户不能为空")
	}
	if amount <= 0 {
		return errors.New("转账金额必须大于0")
	}
	if amount > a.balance {
		return errors.New("余额不足，无法转账")
	}

	// 先扣款，再收款
	a.balance -= amount
	target.balance += amount
	return nil
}

// String 返回账户的字符串表示
func (a *Account) String() string {
	return a.ID + " (" + a.Owner + ")"
}
