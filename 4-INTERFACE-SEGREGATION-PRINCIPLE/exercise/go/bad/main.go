package main

type Employee interface {
	CalculateSalary() float64
	TakePaidLeave(days int)
	EnrollInHealthInsurance()
}

type Contractor struct{}

func (Contractor) CalculateSalary() float64 {
	return 5000.0 // sabit müqavilə haqqı
}

func (Contractor) TakePaidLeave(days int) {
	panic("contractors don't get paid leave")
}

func (Contractor) EnrollInHealthInsurance() {
	panic("contractors aren't eligible for company insurance")
}
