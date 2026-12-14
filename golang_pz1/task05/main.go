package main

import "fmt"

func main() {
	var rows, columns int
	fmt.Print("Введіть кількість рядків і стовпців: ")
	_, err := fmt.Scan(&rows, &columns)
	if err != nil || rows < 1 || columns < 3 {
		fmt.Println("Потрібен щонайменше один рядок і три стовпці.")
		return
	}

	matrix := make([][]int64, rows)
	for row := range matrix {
		matrix[row] = make([]int64, columns)
		fmt.Printf("Введіть елементи рядка %d: ", row+1)
		for column := range matrix[row] {
			if _, err := fmt.Scan(&matrix[row][column]); err != nil {
				fmt.Println("Елементи матриці мають бути цілими числами.")
				return
			}
		}
	}

	var sum int64
	for _, row := range matrix {
		if value := row[2]; value%2 != 0 {
			sum += value
		}
	}
	fmt.Printf("Сума непарних чисел третього стовпця: %d\n", sum)
}
