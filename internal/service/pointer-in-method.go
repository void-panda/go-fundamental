package service

import "fmt"

type Man struct {
	Name string
}

func (man *Man) Married() { // kurung didepan sebelum nama method adalah struct method
	man.Name = "Mr. " + man.Name
} // saran: untuk method disarankan menggunakan Pointer pada param

func RunPointerInMethod() {
	hamzan := Man{Name: "Hamzan Ganteng"}
	hamzan.Married()
	fmt.Println(hamzan.Name)
}