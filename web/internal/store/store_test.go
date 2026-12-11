package store

import (
	"errors"
	"testing"
)

func TestMemory(t *testing.T) {
	m := NewMemory()
	m.Add("a")
	m.Add("b")

	if got := m.List(); len(got) != 2 || got[0].Text != "a" || got[1].Text != "b" {
		t.Fatalf("List = %+v", got)
	}
	if task, err := m.Done(1); err != nil || !task.Done {
		t.Fatalf("Done(1) = %+v, %v", task, err)
	}
	if err := m.Remove(1); err != nil {
		t.Fatalf("Remove(1) = %v", err)
	}
	if _, err := m.Done(1); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Done(missing) err = %v, want ErrNotFound", err)
	}
	if err := m.Remove(99); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Remove(missing) err = %v, want ErrNotFound", err)
	}
}
