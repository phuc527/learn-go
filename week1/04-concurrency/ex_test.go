package ex

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestParallelSum(t *testing.T) {
	xs := make([]int, 1001)
	for i := range xs {
		xs[i] = i
	}
	for _, w := range []int{1, 3, 8} {
		if got := ParallelSum(xs, w); got != 500500 {
			t.Errorf("workers=%d got %d", w, got)
		}
	}
}

func TestFirstResult(t *testing.T) {
	slow := func() int { time.Sleep(200 * time.Millisecond); return 1 }
	fast := func() int { return 2 }
	if v, err := FirstResult(context.Background(), slow, fast); err != nil || v != 2 {
		t.Fatalf("got %d, %v", v, err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if _, err := FirstResult(ctx, slow); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("want DeadlineExceeded, got %v", err)
	}
}
