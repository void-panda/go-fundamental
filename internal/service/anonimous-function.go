package service

import "fmt"

type isAdmin func(string) bool

func UpdateArticle(userRole string, isAdmin isAdmin) {
	if isAdmin(userRole) {
		fmt.Println("Article Updated Successfully")
	} else {
		fmt.Println("You are not permitted!")
	}
}