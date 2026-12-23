package main

import "fmt"


type Shape interface{
	GetArea() int
}

type Rectangle struct{
	width,height int
}
func NewRectangle(width,height int)*Rectangle{
	return  &Rectangle{
		width: width,
		height: height,
	}
}
func(r *Rectangle)GetArea()int{
	return r.width * r.height 
}

func (r *Rectangle)SetHeight(height int){
	/*
	
	Validiation Operations
	
	*/
	r.height=height
	
}
func (r *Rectangle)SetWidth(width int){
	/*
	
	Validiation Operations
	
	*/
	r.width=width
	
}

type Square struct{
	width int
}

func NewSquare(width int)*Square{
	return &Square{
		width: width,
	}
}

func(s *Square)GetArea()int{return s.width*s.width}

func(s *Square)SetWidth(width int){
	/*
	
	Validiation Operations
	
	*/
	s.width=width
}

func PrintArea(s Shape){
	fmt.Printf("Shape Area: %v\n",s.GetArea())
}


func main(){


	var rect Shape = NewRectangle(5,10)
	var sqr Shape = NewSquare(10)
	PrintArea(rect)
	PrintArea(sqr)
	
}