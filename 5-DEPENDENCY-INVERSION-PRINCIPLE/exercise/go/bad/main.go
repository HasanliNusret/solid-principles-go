package main

import "fmt"

type MySQLDatabase struct{}

func (MySQLDatabase) Save(order string) {
	fmt.Println("Saving order to MySQL: " + order)
}

type OrderProcessor struct {
	database MySQLDatabase
}

func NewOrderProcessor() OrderProcessor {
	return OrderProcessor{database: MySQLDatabase{}}
}

func (p OrderProcessor) Process(order string) {
	fmt.Println("Processing order: " + order)
	p.database.Save(order)
}

func main() {
	processor := NewOrderProcessor()
	processor.Process("Order #1")
}
