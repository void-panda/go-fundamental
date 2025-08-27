package service

import "fmt"

type Customer struct {
	CustomerNumber, Name, Address, Tier string
	Age int
}

func (customer Customer) sayHello()  {
	fmt.Println("Hello i am customer with name", customer.Name)
}

func RunStruct()  {
	var customer1 Customer
	customer1.CustomerNumber = "90as89da8d9as9d8asd9a=asd89as8ds8"
	customer1.Name = "Hamzan Biasa Aja"
	customer1.Address = "Lopok"
	customer1.Age = 21
	customer1.Tier = "Bronze"
	fmt.Println(customer1)

	newCustomer := Customer{
		CustomerNumber: "jk12j31kl2=12k13jk12398sdusdfld",
		Name: "Hamzan Ganteng",
		Address: "Alas",
		Tier: "Diamond",
		Age: 21,
	}
	fmt.Println(newCustomer)


	anotherNewCustomer := Customer{Name: "Hamzan Ganteng Abiezzz"}
	anotherNewCustomer.sayHello() // this is called struct's method

}