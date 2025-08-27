package service

import "fmt"

type Book struct {
	Title, Description string 
	Price int
}

func RunArteriskOperator() {
	book1 := Book{Title: "Atomic Habits", Description: "-", Price: 123}
	book2 := &book1
	fmt.Println("Book 1 :", book1)
	fmt.Println("Book 2 :", book2)
	book2.Price = 999
	fmt.Println("Book 1 :", book1)
	fmt.Println("Book 2 :", book2)
	
	*book2 = Book{Title: "Filosofi Teras", Description: "-", Price: 111}  
	fmt.Println("Book 1 :", book1)
	fmt.Println("Book 2 :", book2)

}