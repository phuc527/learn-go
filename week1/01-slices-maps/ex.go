// Bài 1: slice & map. Chạy: go test ./week1/01-slices-maps
package ex

import "strings"

// WordCount đếm số lần xuất hiện mỗi từ (tách bằng khoảng trắng).
func WordCount(s string) map[string]int {
	counts := make(map[string]int) // map nil thì ghi vào sẽ panic → phải make
	for _, w := range strings.Fields(s) {
		counts[w]++ // key chưa có → zero value 0, nên ++ luôn an toàn
	}
	return counts
}

// Unique trả về slice không trùng, giữ nguyên thứ tự xuất hiện đầu tiên.
func Unique(xs []int) []int {
	seen := make(map[int]struct{}, len(xs)) // struct{} chiếm 0 byte: dùng làm "set"
	out := make([]int, 0, len(xs))          // len 0 (không phải nil), cap đủ → không re-alloc
	for _, x := range xs {
		if _, ok := seen[x]; ok {
			continue
		}
		seen[x] = struct{}{}
		out = append(out, x)
	}
	return out
}

// Reverse đảo slice tại chỗ (không tạo slice mới).
func Reverse(xs []int) {
	for i, j := 0, len(xs)-1; i < j; i, j = i+1, j-1 {
		xs[i], xs[j] = xs[j], xs[i] // slice trỏ chung mảng nền → caller thấy thay đổi
	}
}
