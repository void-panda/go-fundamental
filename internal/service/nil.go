package service

import "fmt"

func NewUser(name string) map[string]string {
	if name == "" {
		return nil
	} else {
		return map[string]string{
			"name": name,
		}
	}
}

func RunNil()  {
	newUser := NewUser("Hamzan")
	if newUser == nil {
		fmt.Println("Data nama kosong!")
	} else {
		fmt.Println("Nama User :", newUser["name"])
	}
}