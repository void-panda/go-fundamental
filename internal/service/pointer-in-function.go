package service

import "fmt"

type Car struct {
	Model, Color string
	Price float32
}

func ChangeCarColor(car *Car)  {
	car.Color = "blue"
}

func RunPointerInFunction() {
	car1 := &Car{Model: "asd012", Color: "red", Price: 123}
	ChangeCarColor(car1)
	fmt.Println(car1.Color)
}