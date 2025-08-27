package service

import "fmt"

func SayHelloWithFilter(name string, filter func(string) string)  {
	fmt.Println("Hello", filter(name))
}