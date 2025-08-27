package service

import (
	"errors"
	"fmt"
)

func pembagian(nilai, pembagi int) (int, error) {
	if pembagi == 0 {
		return 0, errors.New("pembaginya nol tuh") // create new instace of Error
	} else {
		return nilai / pembagi, nil
	}
}

func RunError() {
	hasilBagi, error := pembagian(12, 0)
	if error != nil {
		fmt.Println("Terjadi Error:", error.Error())
	} else {
		fmt.Println("Hasil Pembagian:", hasilBagi)
	}
}