package ex

import (
	"reflect"
	"testing"
)

func TestWordCount(t *testing.T) {
	got := WordCount("go is fun go")
	want := map[string]int{"go": 2, "is": 1, "fun": 1}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestUnique(t *testing.T) {
	tests := []struct {
		in, want []int
	}{
		{[]int{1, 2, 1, 3, 2}, []int{1, 2, 3}},
		{[]int{}, []int{}},
	}
	for _, tt := range tests {
		if got := Unique(tt.in); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("Unique(%v) = %v, want %v", tt.in, got, tt.want)
		}
	}
}

func TestReverse(t *testing.T) {
	xs := []int{1, 2, 3}
	Reverse(xs)
	if !reflect.DeepEqual(xs, []int{3, 2, 1}) {
		t.Fatalf("got %v", xs)
	}
}
