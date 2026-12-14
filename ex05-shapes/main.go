package main

import (
	"fmt"
	"math"
)

type Shape interface {
	Area() float64
	Perimeter() float64
}

type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

func (c Circle) Perimeter() float64 {
	return 2 * math.Pi * c.Radius
}

func (c Circle) String() string {
	return fmt.Sprintf("圆形 半径 %.2f", c.Radius)
}

type Rect struct {
	Width  float64
	Height float64
}

func (r Rect) Area() float64 {
	return r.Width * r.Height
}

func (r Rect) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

func (r Rect) String() string {
	return fmt.Sprintf("矩形 %.2f x %.2f", r.Width, r.Height)
}

type Triangle struct {
	A, B, C float64
}

func (t Triangle) Perimeter() float64 {
	return t.A + t.B + t.C
}

func (t Triangle) Area() float64 {
	s := t.Perimeter() / 2
	return math.Sqrt(s * (s - t.A) * (s - t.B) * (s - t.C))
}

func (t Triangle) String() string {
	return fmt.Sprintf("三角形 %.2f、%.2f、%.2f", t.A, t.B, t.C)
}

var _ Shape = Circle{}
var _ Shape = Rect{}
var _ Shape = Triangle{}

var _ fmt.Stringer = Circle{}
var _ fmt.Stringer = Rect{}
var _ fmt.Stringer = Triangle{}

func description(s Shape) string {
	if named, ok := s.(fmt.Stringer); ok {
		return named.String()
	}
	return fmt.Sprintf("%T", s)
}

func main() {
	shapes := []Shape{
		Circle{Radius: 1},
		Rect{Width: 3, Height: 4},
		Circle{Radius: 2.5},
		Triangle{A: 3, B: 4, C: 5},
	}

	var totalArea float64
	largest := shapes[0]

	for _, shape := range shapes {
		area := shape.Area()
		perimeter := shape.Perimeter()

		fmt.Printf("%-20s 面积 %6.2f  周长 %6.2f\n", description(shape), area, perimeter)

		totalArea += area
		if area > largest.Area() {
			largest = shape
		}
	}

	fmt.Printf("总面积：%.2f\n", totalArea)
	fmt.Printf("面积最大：%s\n", description(largest))
}
