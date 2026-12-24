package main

import "fmt"

type Payable interface {
	CalculateSalary() float64
}
type PaidLeaveEligible interface {
	TakePaidLeave(days int)
}
type InsuranceEligible interface {
	EnrollInHealthInsurance()
}

type FullTimeEmployee interface {
	Payable
	PaidLeaveEligible
	InsuranceEligible
}

func RunPayroll(worker Payable) {
	fmt.Println("Salary: ", worker.CalculateSalary())
}

type Contractor struct{}

func (Contractor) CalculateSalary() float64 {
	return 5000.0 // sabit müqavilə haqqı
}

func main() {
	var worker Payable = Contractor{}

	RunPayroll(worker)

}
