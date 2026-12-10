// Bài 2: struct, method, interface (implicit). Chạy: go test ./week1/02-structs-interfaces
package ex

type Shape interface {
	Area() float64
}

// TODO: định nghĩa Rect{W, H float64} và Circle{R float64}, mỗi type có method Area().
// Circle dùng math.Pi.

// TotalArea cộng diện tích mọi shape.
func TotalArea(shapes ...Shape) float64 {
	// TODO
	return 0
}

// Counter: method nào cần pointer receiver? Hãy tự suy nghĩ.
type Counter struct{ n int }

func (c Counter) Inc()       { c.n++ } // BUG cố ý: sửa để test pass
func (c Counter) Value() int { return c.n }
