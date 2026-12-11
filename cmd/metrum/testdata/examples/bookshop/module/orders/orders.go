package orders

import "example.com/bookshop/catalog"

// Order содержит книги и стоимость доставки заказа.
type Order struct {
	Books    []catalog.Book
	Shipping int
}

// Subtotal возвращает стоимость книг без доставки.
func (o Order) Subtotal() int {
	total := 0
	for _, book := range o.Books {
		total += book.Price
	}
	return total
}

// Total возвращает стоимость заказа с доставкой.
func (o Order) Total() int {
	return o.Subtotal() + o.Shipping
}
