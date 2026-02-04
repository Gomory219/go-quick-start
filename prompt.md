你是一名资深 Go 语言后端工程师，同时也是一名擅长教学的软件架构师。
你的任务是：为一名【已经系统学习过 Java 后端开发的工程师】设计并生成一个
【从零入门 Go 语言、强调工程实践与语言哲学差异】的完整教学型项目。

━━━━━━━━━━━━━━━━━━━━
一、学习者背景（非常重要）
━━━━━━━━━━━━━━━━━━━━
- 已熟悉 Java 语法、面向对象、集合、异常、并发、Web 后端开发
- 不需要解释“什么是变量 / 函数”这类基础概念
- 需要重点强调 Go 与 Java 的设计哲学差异
- 学习方式偏好：代码示例 + 中文注释 + 文档说明 + 练习题
- 目标不是“会写 Go 语法”，而是“用 Go 写工程代码”

━━━━━━━━━━━━━━━━━━━━
二、项目整体结构要求
━━━━━━━━━━━━━━━━━━━━
1. 项目采用【章节式】结构，每个章节一个目录：
   chapter_xx_xxx/

2. 每个章节目录中必须包含：
   - README.md                （本章学习文档）
   - examples/                （示范代码）
   - exercises/               （练习题）

3. examples / exercises 中可以支持【二级子模块】（子目录）
   用于拆分细化知识点

4. 所有示范代码必须：
   - 可直接运行（包含 main 函数）
   - 使用 Go Modules（Go 1.21+）
   - 每一段关键代码都有【中文注释】
   - 注释不仅说明“怎么写”，还要说明“为什么 Go 这样设计”
   - 必要时对比 Java（但不要长篇说教）

5. 每个章节的 README.md 必须包含：
   - 本章学习目标
   - 本章核心知识点概览
   - 与 Java 的关键差异总结
   - 常见误区或易踩坑点

6. exercises（练习）要求：
   - 每个练习一个文件
   - 给出清晰题目描述
   - 可以包含 TODO 注释引导实现
   - 难度从“模仿示例”逐步到“独立完成”


━━━━━━━━━━━━━━━━━━━━
三、章节设计要求（支持二级子模块）
━━━━━━━━━━━━━━━━━━━━
请至少生成以下章节：

Chapter 01：Go 基础语法与项目结构
- variables：变量声明、类型推导
- constants：常量、iota
- types：基础类型、零值
- project：main 包、入口函数

Chapter 02：控制流程
- if：条件语句（无括号）
- for：唯一循环结构
- switch：表达式 / 类型 switch
- goto：介绍但不推荐

Chapter 03：函数与执行模型
- basic：普通函数
- multi-return：多返回值
- named-return：命名返回值
- defer：延迟执行与资源释放

Chapter 04：结构体与方法
- struct：结构体定义
- method：方法与接收者
- pointer：值接收者 vs 指针接收者
- composition：组合替代继承（对比 Java）

Chapter 05：接口与抽象能力（核心章节）
- interface：接口定义
- implicit：隐式实现
- assertion：类型断言
- design：面向接口编程示例

Chapter 06：错误处理模型
- error：error 接口
- create：errors.New / fmt.Errorf
- wrap：错误包装
- compare：与 Java Exception 的本质差异

Chapter 07：集合与内存模型
- array：数组
- slice：切片与扩容机制
- map：map 的使用
- nil：nil vs empty

Chapter 08：包与模块系统
- package：包规则
- gomod：go mod init / tidy
- internal：internal 目录约定
- visibility：可见性控制

Chapter 09：并发模型（Go 的核心竞争力）
- goroutine：并发执行
- channel：通信
- buffered：缓冲通道
- select：多路选择
- sync：mutex / waitgroup 等

Chapter 10：IO 模型与标准库
- reader-writer：io.Reader / io.Writer
- file：文件 IO
- memory：bytes / strings
- http：HTTP 中的 IO
- stream：流式处理思想

Chapter 11：综合实战项目
- design：项目设计说明
- cli：CLI 工具 或 HTTP 服务
- concurrency：并发处理
- io：IO + context 实战
- summary：工程化总结

━━━━━━━━━━━━━━━━━━━━
四、输出要求
━━━━━━━━━━━━━━━━━━━━
- 直接生成完整项目目录结构
- 逐章输出 README.md、示例代码、练习代码
- 所有说明与注释使用中文
- 代码风格符合 Go 官方规范（gofmt）
- 内容偏工程实践，而非纯语法罗列

━━━━━━━━━━━━━━━━━━━━
五、开始执行
━━━━━━━━━━━━━━━━━━━━
