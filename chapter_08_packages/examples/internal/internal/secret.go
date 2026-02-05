// Package internal 演示 Go 的 internal 目录保护机制
//
// Go 的 internal 目录约定：
// 1. internal 目录下的包只能被其父目录或父目录的子目录导入
// 2. 外部模块无法导入 internal 包
// 3. 这是一种编译期强制执行的访问控制
//
// 与 Java 对比：
// Java 使用 private/protected/public 关键字
// Go 使用 internal 目录约定 + 首字母大小写
//
// 注意：本文件位于 internal/internal/ 目录下
// 意味着只有这个 internal 目录的父目录可以导入

package internal

import (
    "fmt"
)

// Secret 表示一个内部秘密数据
// 结构体名首字母大写，可以被外部访问（如果包本身可被导入）
type Secret struct {
    // ID 是公开字段
    ID string
    // value 是私有字段，只能在当前包内访问
    value string
}

// NewSecret 创建一个新的 Secret
// 工厂函数，用于创建实例
func NewSecret(id, value string) *Secret {
    return &Secret{
        ID:    id,
        value: value,
    }
}

// GetValue 获取秘密值
// 首字母大写，可以被外部调用
func (s *Secret) GetValue() string {
    return s.value
}

// SetValue 设置秘密值
func (s *Secret) SetValue(value string) {
    s.value = value
}

// PerformSecretOperation 执行内部操作
// 这是一个只能在内部使用的"复杂"操作示例
func (s *Secret) PerformSecretOperation() string {
    return fmt.Sprintf("Secret operation for %s: %s", s.ID, s.value)
}

// secretHash 内部哈希函数，小写开头，包内私有
func secretHash(s string) string {
    // 简单示例，实际应用中应使用加密哈希
    return "hash:" + s
}

// GetHashedValue 获取哈希后的值
// 暴露内部私有函数的接口
func (s *Secret) GetHashedValue() string {
    return secretHash(s.value)
}

// 全局变量示例
const MaxSecrets = 100 // 导出常量

const defaultSecret = "default" // 私有常量

var secrets []*Secret // 私有切片

// AddSecret 添加秘密到全局存储
func AddSecret(secret *Secret) {
    if len(secrets) < MaxSecrets {
        secrets = append(secrets, secret)
    }
}

// GetSecretCount 获取当前秘密数量
func GetSecretCount() int {
    return len(secrets)
}

// ClearSecrets 清空所有秘密
func ClearSecrets() {
    secrets = nil
}
