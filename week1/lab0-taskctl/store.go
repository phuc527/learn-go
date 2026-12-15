package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

type Task struct {
	ID   int    `json:"id"`
	Text string `json:"text"`
	Done bool   `json:"done"`
}

var ErrNotFound = errors.New("task not found")

// Store đọc/ghi toàn bộ danh sách task từ 1 file JSON.
type Store struct{ path string }

func (s Store) Load() ([]Task, error) {
	b, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return []Task{}, nil // chưa có file = danh sách rỗng, không phải lỗi
	}
	if err != nil {
		return nil, err
	}
	var tasks []Task
	if err := json.Unmarshal(b, &tasks); err != nil {
		return nil, fmt.Errorf("parse %s: %w", s.path, err)
	}
	return tasks, nil
}

func (s Store) Save(tasks []Task) error {
	b, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}
	// Ghi file tạm rồi rename: nếu crash giữa chừng, file cũ không bị hỏng.
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

func (s Store) Add(text string) (Task, error) {
	tasks, err := s.Load()
	if err != nil {
		return Task{}, err
	}
	id := 1
	for _, t := range tasks {
		id = max(id, t.ID+1) // ID không tái sử dụng kể cả sau khi rm
	}
	t := Task{ID: id, Text: text}
	return t, s.Save(append(tasks, t))
}

func (s Store) Done(id int) error {
	return s.update(id, func(tasks []Task, i int) []Task {
		tasks[i].Done = true
		return tasks
	})
}

func (s Store) Remove(id int) error {
	return s.update(id, func(tasks []Task, i int) []Task {
		return append(tasks[:i], tasks[i+1:]...)
	})
}

// update tìm task theo id, áp dụng fn rồi lưu. Dùng chung cho Done và Remove.
func (s Store) update(id int, fn func([]Task, int) []Task) error {
	tasks, err := s.Load()
	if err != nil {
		return err
	}
	for i, t := range tasks {
		if t.ID == id {
			return s.Save(fn(tasks, i))
		}
	}
	return fmt.Errorf("id %d: %w", id, ErrNotFound)
}
