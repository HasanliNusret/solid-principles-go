package main

import "fmt"

type OrderRepository interface {
	Save(order string)
}
type MySQLOrderRepository struct{}

func (MySQLOrderRepository) Save(order string) {
	fmt.Println("Saving order to MySQL: " + order)
}

type MongoOrderRepository struct{}

func (MongoOrderRepository) Save(order string) {
	fmt.Println("Saving order to MongoDB: " + order)
}

type InMemoryOrderRepository struct {
	orders []string
}

func (i *InMemoryOrderRepository) Save(order string) {
	i.orders = append(i.orders, order)
	fmt.Println("Saving order: " + order)
}

type OrderProcessor struct {
	database OrderRepository
}

func NewOrderProcessor(db OrderRepository) OrderProcessor {
	return OrderProcessor{database: db}
}

func (p OrderProcessor) Process(order string) {
	fmt.Println("Processing order: " + order)
	p.database.Save(order)
}

func main() {
	order_in_memeory := &InMemoryOrderRepository{}
	processor := NewOrderProcessor(order_in_memeory)
	processor.Process("Order #1")
	processor.Process("Order #2")
	processor.Process("Order #3")

	for i, o := range order_in_memeory.orders {
		fmt.Printf("%d.Orders:%s\n", i, o)
	}
	processorMySQL := NewOrderProcessor(&MySQLOrderRepository{})
	processorMySQL.Process("Mongo Order #1")
}
