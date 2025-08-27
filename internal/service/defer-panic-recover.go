package service

import "fmt"

type User struct {
	Id, Name, Address, Email, Role string
	Age int
}

func logApp() {
	fmt.Println("End of App")
	panicMessage := recover()
	fmt.Println(panicMessage)
}

func bootApp() {
	fmt.Println("App is booting...")
}

func fetchData(uris... string)  {
	var user User
	user.Name = "Hamzan Wahyudi"
	fmt.Println("Name of user:", user.Name)
	for _, uri := range uris {
		fmt.Println("Fetching for", uri)
	}
}

func RunApp(error bool) {
	defer logApp()
	bootApp()
	fetchData("/users", "/todos", "/posts")
	if error {
		panic("Ups.. error!")
	}
}