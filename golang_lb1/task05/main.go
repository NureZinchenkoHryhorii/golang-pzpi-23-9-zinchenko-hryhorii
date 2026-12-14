package main

import (
	"bufio"
	"fmt"
	"io"

	"go-lab-1/internal/console"
)

func analyzeRow(row []int64) (evenSum bool, oddPosition int) {
	parity := int64(0)
	index := -1
	for i, value := range row {
		parity ^= value & 1
		if value%2 != 0 && (index == -1 || value < row[index]) {
			index = i
		}
	}
	return parity == 0, index + 1
}

func run(in *bufio.Reader, out io.Writer) error {
	fmt.Fprint(out, "Кількість рядків і стовпців: ")
	rows, err := console.IntRange(in, 1, 100)
	if err != nil {
		return err
	}
	columns, err := console.IntRange(in, 1, 100)
	if err != nil {
		return err
	}
	matrix := make([][]int64, rows)
	for i := range matrix {
		fmt.Fprintf(out, "Рядок %d: ", i+1)
		row, err := console.Ints(in, columns)
		if err != nil {
			return err
		}
		matrix[i] = row
	}

	fmt.Fprintln(out, "Рядки з парною сумою:")
	found := false
	for i, row := range matrix {
		even, position := analyzeRow(row)
		if !even {
			continue
		}
		found = true
		if position == 0 {
			fmt.Fprintf(out, "Рядок %d: непарних елементів немає.\n", i+1)
		} else {
			fmt.Fprintf(out, "Рядок %d: мінімальне непарне %d, стовпець %d.\n",
				i+1, row[position-1], position)
		}
	}
	if !found {
		fmt.Fprintln(out, "Рядків з парною сумою немає.")
	}
	return nil
}

func main() {
	console.Run(run)
}
