package main

import "net/http"

func main() {
	// 注册处理函数
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {

		w.Write([]byte("Hello, Go!"))
	})

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("OK"))
	})

	// 启动服务器
	http.ListenAndServe(":8080", nil)
}
