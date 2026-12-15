// Bài 2: struct, method, interface (implicit). Chạy: go test ./week1/02-structs-interfaces
package ex

import "math"

type Shape interface {
	Area() float64
}

// Rect và Circle tự động thoả Shape vì có method Area() — không cần "implements".
type Rect struct{ W, H float64 }

func (r Rect) Area() float64 { return r.W * r.H }

type Circle struct{ R float64 }

func (c Circle) Area() float64 { return math.Pi * c.R * c.R }

// TotalArea cộng diện tích mọi shape.
func TotalArea(shapes ...Shape) float64 {
	total := 0.0
	for _, s := range shapes {
		total += s.Area() // dynamic dispatch qua interface
	}
	return total
}

// Counter: Inc sửa state nên cần pointer receiver.
// Value receiver nhận BẢN SAO → c.n++ chỉ tăng bản sao rồi vứt đi.
type Counter struct{ n int }

func (c *Counter) Inc()      { c.n++ }
func (c Counter) Value() int { return c.n }
