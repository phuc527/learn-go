// Lab 0 (cuối tuần 1): CLI quản lý task, lưu file tasks.json. Chỉ dùng stdlib.
//
//	go run ./week1/lab0-taskctl add "Học interface"
//	go run ./week1/lab0-taskctl list
//	go run ./week1/lab0-taskctl done 1
//	go run ./week1/lab0-taskctl rm 1
package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	if err := run(Store{path: "tasks.json"}, os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

// run tách khỏi main để test được (main gọi os.Exit thì không test được).
func run(s Store, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: taskctl add|list|done|rm ...")
	}
	switch args[0] {
	case "add":
		text := strings.TrimSpace(strings.Join(args[1:], " "))
		if text == "" {
			return fmt.Errorf("usage: taskctl add <text>")
		}
		t, err := s.Add(text)
		if err != nil {
			return err
		}
		fmt.Printf("added #%d\n", t.ID)
	case "list":
		tasks, err := s.Load()
		if err != nil {
			return err
		}
		for _, t := range tasks {
			mark := " "
			if t.Done {
				mark = "x"
			}
			fmt.Printf("[%s] %d. %s\n", mark, t.ID, t.Text)
		}
	case "done", "rm":
		if len(args) != 2 {
			return fmt.Errorf("usage: taskctl %s <id>", args[0])
		}
		id, err := strconv.Atoi(args[1])
		if err != nil {
			return fmt.Errorf("invalid id %q", args[1])
		}
		if args[0] == "done" {
			return s.Done(id)
		}
		return s.Remove(id)
	default:
		return fmt.Errorf("unknown command %q", args[0])
	}
	return nil
}
