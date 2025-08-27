package pkg

import (
	"fmt"
	"strings"
)

func Sum(a, b int) int {
	return a + b;
}

func Divide(a, b float64) float64  {
	return a / b;
}

func Fibonacci(n int) int  {
	if n <= 0 {
		return 0;
	} else if n == 1 {
		return 1;
	} else {
		return Fibonacci(n-1) + Fibonacci(n-2)
	}
}

func GetFullname(firstName, lastName string) (string, string) {
	return firstName, lastName
}

func IterateMap(maps map[string]string)  {
	for key, attr := range maps {
		if key == "id" {
			continue
		}
		fmt.Println(key, ":", attr)
	}
}

func FilterName(name string) string {
	if strings.ToLower(name) == "anjing" || strings.ToLower(name) == "babi" {
		return "*****"
	} else {
		return name
	}
}