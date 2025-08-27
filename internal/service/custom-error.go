package service

import "fmt"

// create the struct
type validationError struct {
	Message string
}

// create the struct's method that follow the error contract
func (v *validationError) Error() string {
	return v.Message
}

type notFoundError struct {
	Message string
}

func (v *notFoundError) Error() string {
	return v.Message
}

// == func for use the custom error ==
func submitForm(id string, _data any) (string, error) {
	if id == "" {
		return "Validation Error", &validationError{Message: "ID is empty"}
	} else if id != "123123123" {
		return "Not Found Error", &notFoundError{Message: "Data with id " + id + " is not found"}
	}
	fmt.Println("Submited Data:", _data)
	return "Data Submitted Succesfully", nil
}

func RunCustomError() {
	message, error := submitForm("asdasdasd", "this is data")
	if error == nil {
		fmt.Println("Success! Message:", message)
	} else {
		fmt.Println("Ups... Some Error happened:", error.Error())
	}
}