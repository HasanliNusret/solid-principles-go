package main

import "fmt"

type Invoice struct {
	customerName string
	itemPrices   []float64
}

func NewInvoice(customerName string, itemPrices []float64) *Invoice {
	return &Invoice{
		customerName: customerName,
		itemPrices:   itemPrices,
	}
}

type InvoiceCalculate struct{}

func (ic *InvoiceCalculate) CalculateTotal(i *Invoice) float64 {
	total := 0.0
	for _, price := range i.itemPrices {
		total += price
	}
	return total
}

type InvoicePrint struct{}

func (ip *InvoicePrint) PrintInvoice(i *Invoice, total float64) {
	fmt.Println("Invoice for: " + i.customerName)
	for _, price := range i.itemPrices {
		fmt.Printf(" - $%v\n", price)
	}
	fmt.Printf("Total: $%v\n", total)
}

type InvoiceSaveFile struct{}

func (isf *InvoiceSaveFile) SaveToFile(i *Invoice, filename string) {
	fmt.Println("Saving invoice for", i.customerName, "to", filename)
}

type InvoiceEmail struct{}

func (im *InvoiceEmail) EmailInvoice(i *Invoice, emailAddress string) {
	fmt.Println("Emailing invoice for", i.customerName, "to", emailAddress)
}

func main() {

	inv := NewInvoice("Ali", []float64{10.5, 20, 5.25})
	ic := &InvoiceCalculate{}
	isf := &InvoiceSaveFile{}
	im := &InvoiceEmail{}
	ip := &InvoicePrint{}
	total := ic.CalculateTotal(inv)

	ip.PrintInvoice(inv, total)
	isf.SaveToFile(inv, "invoice.txt")
	im.EmailInvoice(inv, "ali@example.com")
}
