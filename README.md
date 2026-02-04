# Go 语言快速入门教程

> 面向 Java 后端工程师的 Go 语言学习项目

## 📚 项目简介

本项目是一个完整的 Go 语言入门教程，专门为已经熟悉 Java 后端开发的工程师设计。通过对比 Go 与 Java 的设计哲学差异，帮助你快速掌握 Go 语言并具备工程实战能力。

## 🎯 学习目标

完成本教程后，你将能够：

- ✅ 理解 Go 语言的核心语法和特性
- ✅ 掌握 Go 的并发编程模型
- ✅ 理解 Go 与 Java 的设计哲学差异
- ✅ 具备使用 Go 开发后端服务的能力
- ✅ 掌握 Go 项目的工程化实践

## 📖 章节列表

1. **Go 基础语法与项目结构** - 变量、常量、类型、项目组织
2. **控制流程** - if/for/switch/goto
3. **函数与执行模型** - 多返回值、defer、错误处理
4. **结构体与方法** - struct、方法、组合
5. **接口与抽象能力** - 接口、隐式实现、类型断言
6. **错误处理模型** - error 接口、错误包装
7. **集合与内存模型** - array、slice、map
8. **包与模块系统** - package、go mod
9. **并发模型** - goroutine、channel、select
10. **IO 模型与标准库** - io.Reader/Writer、文件操作
11. **综合实战项目** - 完整的后端服务项目

## 🚀 快速开始

### 前置要求

- Go 1.21 或更高版本
- 熟悉 Java 后端开发

### 安装 Go

访问 [golang.org](https://golang.org/dl/) 下载并安装 Go。

### 运行示例

```bash
# 进入章节目录
cd chapter_01_basics/examples/01_project_structure

# 运行示例
go run main.go
```

## 📁 项目结构

```
quick-start-cursor/
├── go.mod                    # Go Modules 配置
├── README.md                 # 项目说明
├── chapter_01_basics/        # 第一章
│   ├── README.md
│   ├── examples/
│   └── exercises/
├── chapter_02_control_flow/  # 第二章
│   ├── README.md
│   ├── examples/
│   └── exercises/
└── ...                       # 其他章节
```

## 🎓 学习建议

1. **按顺序学习**：章节设计循序渐进，建议按顺序学习
2. **动手实践**：每个章节都有练习题，务必完成
3. **对比理解**：注意 Go 与 Java 的差异，理解设计哲学
4. **阅读源码**：查看标准库源码，学习最佳实践

## 📝 代码规范

- 使用 `gofmt` 格式化代码
- 遵循 Go 官方代码规范
- 注释使用中文，清晰说明设计意图

## 🤝 贡献

欢迎提交 Issue 和 Pull Request！

## 📄 许可证

MIT License

---

**开始你的 Go 语言学习之旅吧！** 🚀
