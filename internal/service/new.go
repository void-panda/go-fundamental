package service

import "fmt"

type Animal struct {
	Name, Color string
}

func RunNew() {
	// animal1 := &Animal{}
	animal1 := new(Animal) // or use new() function instead of '&' operator
	animal2 := animal1

	animal2.Name = "Cat"
	fmt.Println("Animal 1 :", animal1)
	fmt.Println("Animal 2 :", animal2)
}