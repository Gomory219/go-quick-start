package main

import "fmt"

func main() {
	var v interface{} = 20
	// var v = 20
	switch t := v.(type) {
	case int:
		fmt.Printf("整形 %v", t)
	case string:
		fmt.Println(t)
	}
}
