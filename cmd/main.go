package main

import (
	"github.com/void-panda/go-short-course/internal/service"
	_ "github.com/void-panda/go-short-course/pkg/blank-identifier"
)

// func myTestFunction(name string)  {
// 	fmt.Println("Hello", name, "I am from Test function!")
// }

func main() {
	// n := 5
	// testFunction := myTestFunction
	// user := map[string]string{
	// 	"id": "129031ok2310293123a-s0dasd",
	// 	"name": "Hamzan Biasa Aja",
	// 	"role": "user",
	// }

	// admin := map[string]string{
	// 	"id": "129031ok2310293123a-s0dasd",
	// 	"name": "Hamzan Ganteng",
	// 	"role": "admin",
	// }

	// myArray := [...]string{
	// 	"Hamzan",
	// 	"Wahyudi",
	// 	"Ganteng",
	// 	"Banget",
	// 	"Asli",
	// 	"Cuy",
	// }

	// mySlice1 := myArray[:4]
	// for _, value := range mySlice1 {
	// 	fmt.Println(value)
	// }

	// total := service.SumAll(1,2,3)
	// fmt.Println("Total Sum :", total)

	// bilanganPrima := []int{1, 2, 3, 5, 7, 11} //slice
	// userProfile := map[string]string{
	// 	"id": "as90d98asd09a0s9da0sdas9d871823=",
	// 	"name": "Hamzan Wahyudi",
	// 	"email": "hamzan@gmail.com",
	// 	"status": "ganteng",
	// }

	// // fmt.Println("Hello Golang!")
	// // service.SayHello("Hamzan Ganteng")
	// fmt.Println("10 + 2 = ", pkg.Sum(10, 2))
	// fmt.Println("12 / 2 = ", pkg.Divide(12, 2))
	// fmt.Println("Fibonacci suku ke-", n, ": ", pkg.Fibonacci(n))
	// fmt.Println(pkg.GetFullname("Hamzan", "Wahyudi"))
	// for _, prima := range bilanganPrima {
	// 	fmt.Println(prima)
	// }

	// pkg.IterateMap(userProfile)

	// testFunction("Hamzan Wahyudi")
	// service.SayHelloWithFilter("Hamzan", pkg.FilterName)

	// // ==> This below check for User 
	// service.UpdateArticle(user["role"], func(role string) bool {
	// 	return role == "admin"
	// })
	
	// // ==> This below check for Admin 
	// service.UpdateArticle(admin["role"], func(role string) bool {
	// 	return role == "admin"
	// })

	// factorialResult := service.GetFactorial(10)
	// fmt.Println(factorialResult)

	// service.RunApp(true)

	// service.RunStruct()

	// service.RunInterface()

	// service.RunEmptyInterface()

	// service.RunNil()

	// service.RunTypeAssertions()

	// service.RunPointer()

	// service.RunArteriskOperator()

	// service.RunNew()

	// service.RunPointerInFunction()

	// service.RunPointerInMethod()

	// fmt.Println(database.GetDatabase())

	// => here... we dont need to use anything that imported from blank-identifier

	// service.RunError()

	service.RunCustomError()
}