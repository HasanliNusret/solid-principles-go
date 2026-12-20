package main

// type Invoice struct {
// 	customerName string
// 	itemPrices   []float64
// }

// func NewInvoice(customerName string, itemPrices []float64) *Invoice {
// 	return &Invoice{
// 		customerName: customerName,
// 		itemPrices:   itemPrices,
// 	}
// }

// func (i *Invoice) CalculateTotal() float64 {
// 	total := 0.0
// 	for _, price := range i.itemPrices {
// 		total += price
// 	}
// 	return total
// }

// func (i *Invoice) PrintInvoice() {
// 	fmt.Println("Invoice for: " + i.customerName)
// 	for _, price := range i.itemPrices {
// 		fmt.Printf(" - $%v\n", price)
// 	}
// 	fmt.Printf("Total: $%v\n", i.CalculateTotal())
// }

// func (i *Invoice) SaveToFile(filename string) {
// 	fmt.Println("Saving invoice to " + filename)
// }

// func (i *Invoice) EmailInvoice(emailAddress string) {
// 	fmt.Println("Emailing invoice to " + emailAddress)
// }

// func main() {
// 	inv := NewInvoice("Ali", []float64{10.5, 20, 5.25})
// 	inv.PrintInvoice()
// 	inv.SaveToFile("invoice.txt")
// 	inv.EmailInvoice("ali@example.com")
// }
