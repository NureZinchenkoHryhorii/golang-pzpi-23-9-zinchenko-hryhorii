package main

import "fmt"

func main() {
	var number int
	fmt.Print("Введіть трицифрове ціле число: ")
	fmt.Scan(&number)

	sum := number/100 + number/10%10 + number%10
	fmt.Printf("Сума цифр парна: %t\n", sum%2 == 0)
}
