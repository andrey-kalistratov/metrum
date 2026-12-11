package catalog

// Book описывает книгу в каталоге.
type Book struct {
	Title string
	Price int
}

var books = map[string]Book{
	"go":         {Title: "The Go Programming Language", Price: 30},
	"algorithms": {Title: "Introduction to Algorithms", Price: 45},
}

// Find ищет книгу по коду.
func Find(code string) (Book, bool) {
	book, ok := books[code]
	return book, ok
}
