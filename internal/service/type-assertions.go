package service

import "fmt"

func random() any {
	return []int{1,2,3,4}
}

func RunTypeAssertions()  {
	// == BAD WAY TO ASSERTION THE TYPE ==
	// result := random().(string) // this syntax is called type assertion (changing data type)
	// fmt.Println(result)

	// resultInt := random().(int)
	// fmt.Println(resultInt) // expect is panic

	// == RIGHT WAY TO ASSERTION THE TYPE ==
	result := random()
	switch val := result.(type) {
	case string:
		fmt.Println("Value :", val)
	case int:
		fmt.Println("value is times with 2 :", val*2)
	case bool:
		fmt.Println("Are you gay? :", val)
	case []int:
		for _, value := range val {
			fmt.Print(value, ",")
		}
	default:
		fmt.Println("I have no idea.")
	}

}