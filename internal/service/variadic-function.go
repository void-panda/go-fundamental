package service

func SumAll(numbers... int) int { // that tree dots is the same concept as 'rest params' in JS
	result := 0
	for _, number := range numbers {
		result += number
	}

	return result
}