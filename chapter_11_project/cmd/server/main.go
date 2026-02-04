package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	fmt.Println("=== 任务管理系统 ===")
	fmt.Println("服务器启动在 :8080")

	// 注册路由
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/tasks", tasksHandler)

	// 启动服务器
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal("服务器启动失败:", err)
	}
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "欢迎使用任务管理系统！")
}

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "GET":
		fmt.Fprintf(w, "获取任务列表")
	case "POST":
		fmt.Fprintf(w, "创建任务")
	default:
		http.Error(w, "方法不允许", http.StatusMethodNotAllowed)
	}
}
