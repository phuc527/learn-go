// Bài 3: error, sentinel, wrap với %w, errors.Is/As. Chạy: go test ./week1/03-errors
package ex

import (
	"errors"
	"fmt"
)

var ErrNotFound = errors.New("not found")

// ValidationError là custom error type.
type ValidationError struct{ Field string }

func (e *ValidationError) Error() string { return "invalid field: " + e.Field }

var users = map[int]string{1: "phuc"}

func FindUser(id int) (string, error) {
	if id <= 0 {
		return "", &ValidationError{Field: "id"} // caller lấy ra bằng errors.As
	}
	name, ok := users[id]
	if !ok {
		// %w giữ ErrNotFound trong chuỗi lỗi → errors.Is vẫn nhận ra, message có ngữ cảnh.
		return "", fmt.Errorf("user %d: %w", id, ErrNotFound)
	}
	return name, nil
}
