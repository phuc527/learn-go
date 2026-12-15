package main

import (
	"errors"
	"path/filepath"
	"testing"
)

func TestStore(t *testing.T) {
	s := Store{path: filepath.Join(t.TempDir(), "tasks.json")} // thư mục tạm, tự xoá sau test

	if tasks, err := s.Load(); err != nil || len(tasks) != 0 {
		t.Fatalf("empty Load = %v, %v", tasks, err)
	}
	s.Add("a")
	s.Add("b")
	if err := s.Done(1); err != nil {
		t.Fatal(err)
	}
	if err := s.Remove(2); err != nil {
		t.Fatal(err)
	}
	if t3, _ := s.Add("c"); t3.ID != 2 {
		t.Fatalf("new id = %d, want 2 (max+1)", t3.ID)
	}

	tasks, _ := s.Load()
	if len(tasks) != 2 || !tasks[0].Done || tasks[1].Text != "c" {
		t.Fatalf("tasks = %+v", tasks)
	}

	// table-driven: id không tồn tại phải trả ErrNotFound
	for _, tc := range []struct {
		name string
		op   func(int) error
	}{{"done", s.Done}, {"rm", s.Remove}} {
		if err := tc.op(99); !errors.Is(err, ErrNotFound) {
			t.Errorf("%s(99) err = %v", tc.name, err)
		}
	}
}

func TestRunErrors(t *testing.T) {
	s := Store{path: filepath.Join(t.TempDir(), "tasks.json")}
	for _, args := range [][]string{{}, {"add"}, {"done", "x"}, {"rm"}, {"bogus"}} {
		if err := run(s, args); err == nil {
			t.Errorf("run(%q) want error", args)
		}
	}
}
