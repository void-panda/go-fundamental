package service

import "fmt"

type Address struct {
	City, Province, Country string
}

func RunPointer() {
	address1 := Address{City: "Sumbawa", Province: "NTB", Country: "Indonesia"}

	address2 := &address1
	address2.City = "Lombok"

	fmt.Println(address1)
	fmt.Println(address2)
}