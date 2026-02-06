package main

import "fmt"

// 练习5：面向接口编程

// 题目描述：
// 实现一个简单的"数据持久化"系统，支持多种存储后端。
// 要求：
// 1. 定义 Storage 接口（Save(key string, data []byte) error, Load(key string) ([]byte, error)）
// 2. 实现 MemoryStorage（内存存储）
// 3. 实现 FileStorage（文件存储，模拟）
// 4. 定义 DataService 结构体，依赖 Storage 接口
// 5. 实现 SaveUser 和 LoadUser 方法

// TODO: 定义 Storage 接口
type Storage interface {
	// 在这里定义方法
	Save(string, []byte) error
	Load(string) ([]byte, error)
}

// TODO: 实现 MemoryStorage
type MemoryStorage struct {
	// 在这里定义字段（使用 map[string][]byte）
	Content map[string][]byte
}

func NewMemoryStorage() *MemoryStorage {
	// 在这里实现
	return &MemoryStorage{
		Content: make(map[string][]byte),
	}
}

func (m *MemoryStorage) Save(key string, data []byte) error {
	// 在这里实现
	m.Content[key] = data
	return nil
}

func (m *MemoryStorage) Load(key string) ([]byte, error) {
	// 在这里实现
	return m.Content[key], nil
}

// TODO: 实现 FileStorage（模拟）
type FileStorage struct {
	// 在这里定义字段
	path string
}

func NewFileStorage(path string) *FileStorage {
	// 在这里实现
	return &FileStorage{
		path: path,
	}
}

func (f *FileStorage) Save(key string, data []byte) error {
	// 在这里实现（模拟：打印保存信息）
	fmt.Println("保存到文件成功")
	return nil
}

func (f *FileStorage) Load(key string) ([]byte, error) {
	// 在这里实现（模拟：返回固定数据）
	return []byte("Hello Go!"), nil
}

// TODO: 定义 DataService（依赖 Storage 接口）
type DataService struct {
	// 在这里定义字段
	storage Storage
}

func NewDataService(storage Storage) *DataService {
	// 在这里实现
	return &DataService{
		storage: storage,
	}
}

func (d *DataService) SaveUser(userID string, data []byte) error {
	// 在这里实现
	// 提示：使用 storage.Save("user:"+userID, data)
	d.storage.Save(userID, data)
	return nil
}

func (d *DataService) LoadUser(userID string) ([]byte, error) {
	// 在这里实现
	return d.storage.Load(userID)
}

func main() {
	fmt.Println("=== 练习5：面向接口编程 ===")

	// 使用内存存储
	memoryStorage := NewMemoryStorage()
	service1 := NewDataService(memoryStorage)
	service1.SaveUser("1", []byte("user data 1"))
	data1, _ := service1.LoadUser("1")
	fmt.Printf("从内存加载: %s\n", string(data1))

	// 使用文件存储
	fileStorage := NewFileStorage("/data")
	service2 := NewDataService(fileStorage)
	service2.SaveUser("2", []byte("user data 2"))
	data2, _ := service2.LoadUser("2")
	fmt.Printf("从文件加载: %s\n", string(data2))
}
