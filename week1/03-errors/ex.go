// Bài 3: error, sentinel, wrap với %w, errors.Is/As. Chạy: go test ./week1/03-errors
package ex

import "errors"

var ErrNotFound = errors.New("not found")

// ValidationError là custom error type.
type ValidationError struct{ Field string }

func (e *ValidationError) Error() string { return "invalid field: " + e.Field }

var users = map[int]string{1: "phuc"}

// FindUser: id <= 0 trả *ValidationError{Field: "id"};
// không có trả lỗi WRAP ErrNotFound kèm ngữ cảnh, vd "user 9: not found".
func FindUser(id int) (string, error) {
	// TODO
	return "", nil
}
