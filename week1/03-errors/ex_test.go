package ex

import (
	"errors"
	"testing"
)

func TestFindUser(t *testing.T) {
	if name, err := FindUser(1); err != nil || name != "phuc" {
		t.Fatalf("FindUser(1) = %q, %v", name, err)
	}

	_, err := FindUser(9)
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
	if err.Error() == ErrNotFound.Error() {
		t.Fatal("hãy wrap lỗi kèm ngữ cảnh (fmt.Errorf + %w)")
	}

	_, err = FindUser(0)
	var ve *ValidationError
	if !errors.As(err, &ve) || ve.Field != "id" {
		t.Fatalf("want *ValidationError{id}, got %v", err)
	}
}
