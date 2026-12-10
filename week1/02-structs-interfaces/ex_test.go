package ex

import (
	"math"
	"testing"
)

func TestTotalArea(t *testing.T) {
	got := TotalArea(Rect{W: 2, H: 3}, Circle{R: 1})
	if want := 6 + math.Pi; math.Abs(got-want) > 1e-9 {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestCounter(t *testing.T) {
	var c Counter
	c.Inc()
	c.Inc()
	if c.Value() != 2 {
		t.Fatalf("got %d want 2", c.Value())
	}
}
