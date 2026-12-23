package main

import "fmt"
type Resizable interface {
	SetWidth(width int)
	SetHeight(height int)
	GetArea() int
}

type Rectangle struct {
	width, height int
}

func (r *Rectangle) SetWidth(width int)   { r.width = width }
func (r *Rectangle) SetHeight(height int) { r.height = height }
func (r *Rectangle) GetArea() int         { return r.width * r.height }

type Square struct {
	Rectangle
}

func (s *Square) SetWidth(width int) {
	s.width = width
	s.height = width // hündürlüyü eninə bərabər edir
}

func (s *Square) SetHeight(height int) {
	s.width = height
	s.height = height
}

func main(){
	var rect Resizable = &Square{}
	rect.SetWidth(5)
	rect.SetHeight(10)
	fmt.Println(rect.GetArea()) // gözlənilən 50, əslində 100
}