package main

import "fmt"

func main() {
	fmt.Println("=== 面向接口编程示例 ===")

	demonstrateInterfaceComposition()
	demonstrateDependencyInjection()
	demonstrateMocking()
}

// demonstrateInterfaceComposition 演示接口组合
// Go 通过组合小接口构建大接口
func demonstrateInterfaceComposition() {
	fmt.Println("\n--- 接口组合 ---")

	// 小接口：单一职责
	type Reader interface {
		Read([]byte) (int, error)
	}

	type Writer interface {
		Write([]byte) (int, error)
	}

	type Closer interface {
		Close() error
	}

	// 组合接口：通过嵌入小接口
	type ReadWriter interface {
		Reader
		Writer
	}

	type ReadWriteCloser interface {
		Reader
		Writer
		Closer
	}

	// 实现组合接口
	file := &FileWithClose{name: "data.txt"}
	var rwc ReadWriteCloser = file

	data := make([]byte, 100)
	rwc.Read(data)
	rwc.Write([]byte("hello"))
	rwc.Close()

	// 设计原则：
	// 1. 接口应该小（1-3 个方法）
	// 2. 通过组合扩展
	// 3. 不要定义大接口
}

// Reader 接口
type Reader interface {
	Read([]byte) (int, error)
}

// Writer 接口
type Writer interface {
	Write([]byte) (int, error)
}

// Closer 接口
type Closer interface {
	Close() error
}

// ReadWriter 组合接口
type ReadWriter interface {
	Reader
	Writer
}

// ReadWriteCloser 组合接口
type ReadWriteCloser interface {
	Reader
	Writer
	Closer
}

// FileWithClose 实现 ReadWriteCloser
type FileWithClose struct {
	name string
}

func (f *FileWithClose) Read(data []byte) (int, error) {
	fmt.Printf("从 %s 读取\n", f.name)
	return len(data), nil
}

func (f *FileWithClose) Write(data []byte) (int, error) {
	fmt.Printf("写入 %s: %s\n", f.name, string(data))
	return len(data), nil
}

func (f *FileWithClose) Close() error {
	fmt.Printf("关闭 %s\n", f.name)
	return nil
}

// demonstrateDependencyInjection 演示依赖注入
// 面向接口编程：依赖接口而非具体类型
func demonstrateDependencyInjection() {
	fmt.Println("\n--- 依赖注入 ---")

	// 定义接口
	type Logger interface {
		Log(message string)
	}

	// 实现1：控制台日志
	type ConsoleLogger struct{}

	func (c ConsoleLogger) Log(message string) {
		fmt.Printf("[控制台] %s\n", message)
	}

	// 实现2：文件日志
	type FileLogger struct {
		filename string
	}

	func (f FileLogger) Log(message string) {
		fmt.Printf("[文件:%s] %s\n", f.filename, message)
	}

	// 服务依赖接口
	type Service struct {
		logger Logger  // 依赖接口
	}

	func (s Service) DoWork() {
		s.logger.Log("开始工作")
		s.logger.Log("完成工作")
	}

	// 注入不同的实现
	service1 := Service{logger: ConsoleLogger{}}
	service1.DoWork()

	service2 := Service{logger: FileLogger{filename: "app.log"}}
	service2.DoWork()

	// 优势：
	// 1. 解耦：Service 不依赖具体实现
	// 2. 可测试：容易创建 mock
	// 3. 灵活：可以切换实现
}

// Logger 接口
type Logger interface {
	Log(message string)
}

// ConsoleLogger 控制台日志
type ConsoleLogger struct{}

func (c ConsoleLogger) Log(message string) {
	fmt.Printf("[控制台] %s\n", message)
}

// FileLogger 文件日志
type FileLogger struct {
	filename string
}

func (f FileLogger) Log(message string) {
	fmt.Printf("[文件:%s] %s\n", f.filename, message)
}

// Service 服务（依赖接口）
type Service struct {
	logger Logger
}

func (s Service) DoWork() {
	s.logger.Log("开始工作")
	s.logger.Log("完成工作")
}

// demonstrateMocking 演示 Mock 对象
// 接口使得创建 Mock 对象变得容易
func demonstrateMocking() {
	fmt.Println("\n--- Mock 对象 ---")

	// 定义接口
	type Database interface {
		Query(sql string) ([]map[string]interface{}, error)
	}

	// Mock 实现（用于测试）
	type MockDatabase struct {
		results []map[string]interface{}
	}

	func (m MockDatabase) Query(sql string) ([]map[string]interface{}, error) {
		fmt.Printf("Mock 查询: %s\n", sql)
		return m.results, nil
	}

	// 真实实现
	type RealDatabase struct {
		connection string
	}

	func (r RealDatabase) Query(sql string) ([]map[string]interface{}, error) {
		fmt.Printf("真实查询: %s\n", sql)
		return nil, nil
	}

	// 业务逻辑依赖接口
	type UserService struct {
		db Database
	}

	func (u UserService) GetUsers() {
		results, _ := u.db.Query("SELECT * FROM users")
		fmt.Printf("获取到 %d 条记录\n", len(results))
	}

	// 测试时使用 Mock
	mockDB := MockDatabase{
		results: []map[string]interface{}{
			{"id": 1, "name": "Alice"},
			{"id": 2, "name": "Bob"},
		},
	}
	service := UserService{db: mockDB}
	service.GetUsers()

	// 生产环境使用真实实现
	realDB := RealDatabase{connection: "localhost:3306"}
	service2 := UserService{db: realDB}
	service2.GetUsers()
}

// Database 接口
type Database interface {
	Query(sql string) ([]map[string]interface{}, error)
}

// MockDatabase Mock 实现
type MockDatabase struct {
	results []map[string]interface{}
}

func (m MockDatabase) Query(sql string) ([]map[string]interface{}, error) {
	fmt.Printf("Mock 查询: %s\n", sql)
	return m.results, nil
}

// RealDatabase 真实实现
type RealDatabase struct {
	connection string
}

func (r RealDatabase) Query(sql string) ([]map[string]interface{}, error) {
	fmt.Printf("真实查询: %s\n", sql)
	return nil, nil
}

// UserService 用户服务
type UserService struct {
	db Database
}

func (u UserService) GetUsers() {
	results, _ := u.db.Query("SELECT * FROM users")
	fmt.Printf("获取到 %d 条记录\n", len(results))
}
