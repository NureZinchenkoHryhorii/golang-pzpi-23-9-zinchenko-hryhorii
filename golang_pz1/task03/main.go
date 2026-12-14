package main

import "fmt"

func main() {
	var number int64
	fmt.Print("Введіть ціле число: ")
	if _, err := fmt.Scan(&number); err != nil {
		fmt.Println("Потрібно ввести ціле число.")
		return
	}

	last := number % 10
	var squareLast int
	switch last {
	case 0:
		squareLast = 0
	case 1, -1, 9, -9:
		squareLast = 1
	case 2, -2, 8, -8:
		squareLast = 4
	case 3, -3, 7, -7:
		squareLast = 9
	case 4, -4, 6, -6:
		squareLast = 6
	case 5, -5:
		squareLast = 5
	}
	fmt.Printf("Остання цифра квадрата: %d\n", squareLast)
}
