package service

import "fmt"

func Ups() (any, any) {
	// return "Ups..."
	return map[string]string{"id": "asdasd", "name":"dfgdfg", "email":"poipoi"}, "Ups..."
}

func RunEmptyInterface() {
	data, message := Ups()
	fmt.Println(data, message)
}