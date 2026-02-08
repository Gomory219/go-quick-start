package main

import (
	"fmt"
	"strings"
	"time"
)

// TODO: strings.Builder 练习
func benchMark1() {
	var sb strings.Builder
	begin := time.Now()
	for range 10000 {
		sb.WriteString("hello")
	}
	result := sb.String()
	end := time.Now()
	fmt.Printf("测试一，写入%v字符，共耗费时长：%v\n", len(result), end.Sub(begin))
}

func benchMark2() {
	begin := time.Now()
	result := ""
	for range 10000 {
		result += "hello"
	}
	end := time.Now()
	fmt.Printf("测试二，写入%v字符，共耗费时长：%v\n", len(result), end.Sub(begin))
}

func benchMark3() {
	begin := time.Now()
	var ss []string
	for range 10000 {
		ss = append(ss, "hello")
	}
	result := strings.Join(ss, "")
	end := time.Now()
	fmt.Printf("测试三，写入%v字符，共耗费时长：%v\n", len(result), end.Sub(begin))
}
func main() {
	fmt.Println("=== strings.Builder 性能练习 ===")

	// TODO: 1. 实现三种拼接方式
	// TODO: 2. 拼接 10000 次 "hello"
	// TODO: 3. 测量并对比性能
	benchMark1()
	benchMark2()
	benchMark3()
}
