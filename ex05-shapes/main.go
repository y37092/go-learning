// 利用Shape接口计算图形的周长和面积
//
// 用法：
//
//	go run .
package main

import (
	"fmt"
	"math"
)

// Shape 描述所有图形都需要提供的面积和周长计算方法。
type Shape interface {
	Area() float64
	Perimeter() float64
}

// Circle 使用半径描述圆。
type Circle struct {
	Radius float64
}

// Area 返回圆的面积：πr²。
func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

// Perimeter 返回圆的周长：2πr。
func (c Circle) Perimeter() float64 {
	return 2 * math.Pi * c.Radius
}

// String 提供圆的可读描述，供格式化输出使用。
func (c Circle) String() string {
	return fmt.Sprintf("圆形 半径 %.2f", c.Radius)
}

// Rect 使用宽和高描述矩形。
type Rect struct {
	Width  float64
	Height float64
}

// Area 返回矩形的面积：宽 × 高。
func (r Rect) Area() float64 {
	return r.Width * r.Height
}

// Perimeter 返回矩形的周长：2 × (宽 + 高)。
func (r Rect) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

// String 提供矩形的可读描述。
func (r Rect) String() string {
	return fmt.Sprintf("矩形 %.2f x %.2f", r.Width, r.Height)
}

// Triangle 使用三条边的长度描述三角形。
type Triangle struct {
	A, B, C float64
}

// Perimeter 返回三角形三条边长度之和。
func (t Triangle) Perimeter() float64 {
	return t.A + t.B + t.C
}

// Area 使用海伦公式，根据三条边计算三角形面积。
func (t Triangle) Area() float64 {
	s := t.Perimeter() / 2
	return math.Sqrt(s * (s - t.A) * (s - t.B) * (s - t.C))
}

// String 提供三角形的可读描述。
func (t Triangle) String() string {
	return fmt.Sprintf("三角形 %.2f、%.2f、%.2f", t.A, t.B, t.C)
}

// 以下赋值是编译期接口检查：若类型没有实现接口，代码将无法通过编译。
var _ Shape = Circle{}
var _ Shape = Rect{}
var _ Shape = Triangle{}

// 三种图形也都实现了 fmt.Stringer 接口。
var _ fmt.Stringer = Circle{}
var _ fmt.Stringer = Rect{}
var _ fmt.Stringer = Triangle{}

// description 优先使用 Stringer 提供的名称；没有实现时退回到类型名称。
func description(s Shape) string {
	if named, ok := s.(fmt.Stringer); ok {
		return named.String()
	}
	return fmt.Sprintf("%T", s)
}

func main() {
	// 将不同具体类型的图形放入同一个 Shape 切片，体现接口的多态性。
	shapes := []Shape{
		Circle{Radius: 1},
		Rect{Width: 3, Height: 4},
		Circle{Radius: 2.5},
		Triangle{A: 3, B: 4, C: 5},
	}

	var totalArea float64
	// 先假定第一个图形面积最大，遍历时再按计算结果更新。
	largest := shapes[0]

	for _, shape := range shapes {
		// 通过接口调用方法，无需关心当前元素的具体图形类型。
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
