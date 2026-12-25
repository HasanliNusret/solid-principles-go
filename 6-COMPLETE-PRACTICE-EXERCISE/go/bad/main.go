package main

import "fmt"

type OrderService struct{}

func (OrderService) Checkout(paymentType string, amount float64, email string) {
	// endirim
	if amount > 1000 {
		amount = amount * 0.9
	}

	// ödəniş
	if paymentType == "credit" {
		fmt.Println("Processing credit card")
	} else if paymentType == "paypal" {
		fmt.Println("Processing PayPal")
	} else if paymentType == "bank" {
		fmt.Println("Processing bank transfer")
	}

	// sifarişi saxla
	fmt.Println("Saving order to database")

	// email
	fmt.Println("Sending email to " + email)

	// loq
	fmt.Println("Logging transaction")
}

func (OrderService) Refund(paymentType string, amount float64) {
	if paymentType == "credit" || paymentType == "paypal" {
		fmt.Println("Refund processed")
	} else {
		panic("refund not supported")
	}
}

// main nümunə üçün mənim əlavəmdir
func main() {
	s := OrderService{}
	s.Checkout("credit", 1500, "user@example.com")
	s.Refund("credit", 100)
}
