package main

import "fmt"

type Discount interface {
	GetDiscount() float64
}

type Regular struct{}

func (Regular) GetDiscount() float64 {
	return 0.0
}

type Premium struct{}

func (Premium) GetDiscount() float64 {
	return 0.1
}

type Vip struct{}

func (Vip) GetDiscount() float64 {
	return 0.2
}

type StudentCustomerDiscount struct{}

func (StudentCustomerDiscount) GetDiscount() float64 {
	return 0.15
}

func Total(d Discount, amount float64, customerType string) string {
	return fmt.Sprintf("%-8s -> %.2f\n", customerType, amount*(1-d.GetDiscount()))

}

func main() {

	amount := 200.0

	customers := []Discount{Regular{}, Premium{}, Vip{}, StudentCustomerDiscount{}}

	for i, t := range []string{"regular", "premium", "vip", "Student Customer Discount"} {
		fmt.Println(Total(customers[i], amount, t))
	}
}
