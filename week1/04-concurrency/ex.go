// Bài 4: goroutine, channel, WaitGroup, context. Chạy: go test -race ./week1/04-concurrency
package ex

import "context"

// ParallelSum chia xs thành `workers` phần, mỗi goroutine cộng 1 phần, gom kết quả qua channel.
func ParallelSum(xs []int, workers int) int {
	// TODO
	return 0
}

// FirstResult chạy mọi fn song song, trả kết quả của fn xong ĐẦU TIÊN.
// Nếu ctx bị huỷ trước thì trả ctx.Err(). Gợi ý: select.
func FirstResult(ctx context.Context, fns ...func() int) (int, error) {
	// TODO
	return 0, nil
}
