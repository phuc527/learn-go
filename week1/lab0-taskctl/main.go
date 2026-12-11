// Lab 0 (cuối tuần 1): CLI quản lý task, lưu file tasks.json. Chỉ dùng stdlib.
//
//	go run ./week1/lab0-taskctl add "Học interface"
//	go run ./week1/lab0-taskctl list
//	go run ./week1/lab0-taskctl done 1
//	go run ./week1/lab0-taskctl rm 1
//
// Yêu cầu: tách logic (store.go) khỏi main, viết store_test.go (table-driven, dùng t.TempDir()).
package main

import (
	"fmt"
	"os"
)

type Task struct {
	ID   int    `json:"id"`
	Text string `json:"text"`
	Done bool   `json:"done"`
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: taskctl add|list|done|rm ...")
		os.Exit(1)
	}
	// TODO: switch os.Args[1]
}
