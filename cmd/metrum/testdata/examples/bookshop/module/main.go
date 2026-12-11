package main

import (
	"fmt"
	"log"

	"example.com/bookshop/catalog"
	"example.com/bookshop/orders"
)

func main() {
	book, ok := catalog.Find("go")
	if !ok {
		log.Fatal("book not found")
	}

	order := orders.Order{Books: []catalog.Book{book}, Shipping: 5}
	fmt.Printf("%s: $%d including shipping\n", book.Title, order.Total())
}
