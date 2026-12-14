package main

import (
	"fmt"
	"strings"
)

func main() {
	var input string
	fmt.Print("Введіть натуральне число: ")
	if _, err := fmt.Scan(&input); err != nil {
		fmt.Println("Потрібно ввести натуральне число.")
		return
	}

	number := strings.TrimLeft(input, "0")
	if number == "" {
		fmt.Println("Натуральне число має бути більшим за нуль.")
		return
	}

	last := len(number) - 1
	result := make([]byte, len(number))
	for i := range result {
		digit := number[i]
		if digit < '0' || digit > '9' {
			fmt.Println("Потрібно ввести натуральне число.")
			return
		}
		switch i {
		case 0:
			result[last] = digit
		case last:
			result[0] = digit
		default:
			result[i] = digit
		}
	}

	fmt.Printf("Число після перестановки: %s\n",
		strings.TrimLeft(string(result), "0"))
}
