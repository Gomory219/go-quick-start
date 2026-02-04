package main

import "fmt"

func main() {
	fmt.Println("状态码 200:", getStatusMessage(200))
	fmt.Println("状态码 400:", getStatusMessage(400))
	fmt.Println("状态码 401:", getStatusMessage(401))
	fmt.Println("状态码 404:", getStatusMessage(404))
	fmt.Println("状态码 500:", getStatusMessage(500))
}

func getStatusMessage(code int) string {
	const (
		StatusOK = 200 + iota
	)
	const (
		StatusBadRequest = 400 + iota
		StatusUnauthorized
		_
		_
		StatusNotFound
	)
	const (
		StatusInternalServerError = 500 + iota
	)
	switch code {
	case StatusOK:
		return "OK（请求成功）"
	case StatusBadRequest:
		return "Bad Request（客户端请求参数错误）"
	case StatusUnauthorized:
		return "Unauthorized（未授权，需要身份验证）"
	case StatusNotFound:
		return "Not Found（请求的资源不存在）"
	case StatusInternalServerError:
		return "Internal Server Error（服务器内部错误）"
	default:
		return "Unknown Status Code（未知状态码）"
	}
}
