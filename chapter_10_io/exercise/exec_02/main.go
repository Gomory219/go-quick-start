package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// TODO: 文件读写练习

type Config struct {
	cfgs map[string]string
}

func (cfg *Config) Save(path string) error {
	// file, err := os.OpenFile("file.txt", os.O_APPEND|os.O_WRONLY, 0644)
	file, err := os.Create(path) // 如果不存在就创建
	if err != nil {
		return err
	}
	defer file.Close()
	for key, val := range cfg.cfgs {
		fmt.Fprintf(file, "%v = %v\n", key, val)
	}
	return nil
}

func (cfg *Config) Load(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		config := scanner.Text()
		segments := strings.Split(config, "=")
		segments[0] = strings.TrimSpace(segments[0])
		segments[1] = strings.TrimSpace(segments[1])
		cfg.cfgs[segments[0]] = segments[1]
	}
	return nil
}

func main() {
	fmt.Println("=== 文件读写练习 ===")

	// TODO: 1. 定义 Config 结构体
	// TODO: 2. 实现 Save 方法
	// TODO: 3. 实现 Load 方法
	// TODO: 4. 在 main 中测试读写
	config := &Config{cfgs: make(map[string]string)}
	config.cfgs["host"] = "101.54.215.151"
	config.cfgs["password"] = "123321"
	config.cfgs["port"] = "8080"

	err := config.Save("./conifg.properties")
	if err != nil {
		fmt.Printf("%v\n", err)
		return
	}
	configCopy := &Config{cfgs: map[string]string{}}
	configCopy.Load("./conifg.properties")

}
