# 编译与运行示例

本目录演示如何使用 Go 的编译和运行命令。

## 运行示例

### 方式1：直接运行（推荐用于开发）

```bash
go run main.go
```

**特点：**
- 编译 + 执行一步完成
- 不生成可执行文件
- 适合快速测试代码
- 类似 Java 的 `java Main.java`（Java 11+）

### 方式2：编译后运行

```bash
# 编译
go build main.go

# Windows 运行
.\main.exe

# Linux/Mac 运行
./main
```

**特点：**
- 生成可执行文件（Windows: `.exe`，Linux/Mac: 无扩展名）
- 可执行文件是**单一文件**，包含所有依赖
- 无需安装 Go 环境即可运行
- 类似 Java 的 `javac Main.java` + `java Main`，但 Go 生成的是原生二进制文件

### 方式3：指定输出文件名

```bash
go build -o app main.go
```

### 方式4：编译整个包

```bash
# 在包目录下
go build

# 或指定包路径
go build ./chapter01_basics/example/04_compile_run
```

## 跨平台编译

Go 支持交叉编译，可以在一台机器上编译出其他平台的可执行文件：

```bash
# 编译 Linux 版本
GOOS=linux GOARCH=amd64 go build -o app-linux main.go

# 编译 Windows 版本
GOOS=windows GOARCH=amd64 go build -o app-windows.exe main.go

# 编译 Mac 版本
GOOS=darwin GOARCH=amd64 go build -o app-mac main.go
```

**与 Java 对比：**
- Java: 一次编译，到处运行（需要 JVM）
- Go: 一次编译，生成目标平台的原生二进制文件（无需运行时）

## 其他常用命令

```bash
# 格式化代码（类似 Java 的格式化工具）
go fmt ./...

# 运行测试
go test ./...

# 查看文档
go doc fmt.Println

# 下载依赖
go mod download

# 整理依赖
go mod tidy
```
