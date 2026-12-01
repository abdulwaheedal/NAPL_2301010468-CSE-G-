package main

import "fmt"

type Book struct {
	Title  string
	Price  float64
	Copies int
}

func (b Book) TotalValue() float64 {
	return b.Price * float64(b.Copies)
}

// A pointer receiver (*Book) is needed because a value receiver (Book) only
// receives a copy of the struct—any changes made to a copy would be lost
// once the method finishes.
func (b *Book) ApplyDiscount(percent float64) {
	discountAmount := b.Price * (percent / 100.0)
	b.Price = b.Price - discountAmount
}

func main() {
	book1 := Book{
		Title:  "The Go Programming Language",
		Price:  50.00,
		Copies: 10,
	}

	book2 := Book{
		Title:  "To Kill a Mockingbird",
		Price:  500.00,
		Copies: 20,
	}

	fmt.Printf("%s - Total Value: ₹%.2f\n", book1.Title, book1.TotalValue())
	fmt.Printf("%s - Total Value: ₹%.2f\n", book2.Title, book2.TotalValue())

	fmt.Println()

	book1.ApplyDiscount(10)

	fmt.Printf("After 10%% discount on '%s':\n", book1.Title)
	fmt.Printf("New Price: $%.2f\n", book1.Price)
	fmt.Printf("New Total Value: $%.2f\n", book1.TotalValue())
}
