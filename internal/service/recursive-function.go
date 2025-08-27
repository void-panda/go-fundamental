package service

func GetFactorial(number int) int {
	if number == 1 {
		return 1
	} else {
		return number * GetFactorial(number-1)
	}
}