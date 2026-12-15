// Bài 4: goroutine, channel, WaitGroup, context. Chạy: go test -race ./week1/04-concurrency
package ex

import (
	"context"
	"sync"
)

// ParallelSum chia xs thành `workers` phần, mỗi goroutine cộng 1 phần, gom kết quả qua channel.
func ParallelSum(xs []int, workers int) int {
	if workers < 1 {
		workers = 1
	}
	results := make(chan int, workers) // buffered: goroutine gửi xong thoát ngay, không chờ người nhận
	var wg sync.WaitGroup
	chunk := (len(xs) + workers - 1) / workers // chia làm tròn lên, phần cuối có thể ngắn hơn
	for start := 0; start < len(xs); start += chunk {
		end := min(start+chunk, len(xs))
		wg.Add(1)
		go func(part []int) {
			defer wg.Done()
			sum := 0
			for _, x := range part {
				sum += x
			}
			results <- sum
		}(xs[start:end])
	}
	wg.Wait()      // chờ mọi goroutine gửi xong
	close(results) // đóng để range bên dưới biết lúc dừng
	total := 0
	for s := range results {
		total += s
	}
	return total
}

// FirstResult chạy mọi fn song song, trả kết quả của fn xong ĐẦU TIÊN.
// Nếu ctx bị huỷ trước thì trả ctx.Err().
func FirstResult(ctx context.Context, fns ...func() int) (int, error) {
	// Buffer = len(fns): các fn xong sau vẫn gửi được rồi thoát → không rò goroutine.
	ch := make(chan int, len(fns))
	for _, fn := range fns {
		go func() { ch <- fn() }() // Go 1.22+: mỗi vòng lặp có biến fn riêng
	}
	select {
	case v := <-ch:
		return v, nil
	case <-ctx.Done():
		return 0, ctx.Err() // context.DeadlineExceeded hoặc context.Canceled
	}
}
