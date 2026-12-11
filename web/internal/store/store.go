// Package store holds task logic as plain Go, so `go test` works without Next.js.
package store

import (
	"errors"
	"sync"
)

var ErrNotFound = errors.New("task not found")

type Task struct {
	ID   int    `json:"id"`
	Text string `json:"text"`
	Done bool   `json:"done"`
}

// Memory is an in-memory store. Week 3 swaps it for Postgres (pgx + sqlc).
type Memory struct {
	mu     sync.Mutex
	nextID int
	tasks  map[int]Task
}

func NewMemory() *Memory { return &Memory{nextID: 1, tasks: map[int]Task{}} }

func (m *Memory) Add(text string) Task {
	m.mu.Lock()
	defer m.mu.Unlock()
	t := Task{ID: m.nextID, Text: text}
	m.tasks[t.ID] = t
	m.nextID++
	return t
}

// TODO(W2): return tasks sorted by ID.
func (m *Memory) List() []Task {
	return nil
}

// TODO(W2): mark done; return ErrNotFound if id is missing.
func (m *Memory) Done(id int) (Task, error) {
	return Task{}, nil
}

// TODO(W2): delete; return ErrNotFound if id is missing.
func (m *Memory) Remove(id int) error {
	return nil
}
