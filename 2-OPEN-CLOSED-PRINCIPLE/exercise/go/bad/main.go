package main

import "fmt"

type DiscountCalculator struct{}

func (DiscountCalculator) GetDiscount(customerType string) float64 {
	if customerType == "regular" {
		return 0.0
	} else if customerType == "premium" {
		return 0.10
	} else if customerType == "vip" {
		return 0.20
	}
	return 0.0
}

func main() {
	calc := DiscountCalculator{}
	amount := 200.0

	for _, t := range []string{"regular", "premium", "vip"} {
		d := calc.GetDiscount(t)
		fmt.Printf("%-8s -> %.2f\n", t, amount*(1-d))
	}
}
