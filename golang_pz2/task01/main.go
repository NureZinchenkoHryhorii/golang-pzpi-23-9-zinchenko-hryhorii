package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"

	"go-practical-2/internal/console"
)

func readData(in *bufio.Reader, out io.Writer) (dataSet, error) {
	var size int
	fmt.Fprint(out, "Кількість елементів масиву: ")
	if _, err := fmt.Fscan(in, &size); err != nil || size < 1 {
		return dataSet{}, errors.New("Розмір масиву має бути додатним цілим числом.")
	}
	data := dataSet{array: make(IntArray, size)}
	fmt.Fprint(out, "Елементи масиву: ")
	if err := readValues(in, data.array); err != nil {
		return dataSet{}, err
	}

	var rows, columns int
	fmt.Fprint(out, "Кількість рядків і стовпців: ")
	_, err := fmt.Fscan(in, &rows, &columns)
	if err != nil || rows < 1 || columns < 1 {
		return dataSet{}, errors.New("Розміри матриці мають бути додатними.")
	}
	data.matrix = make(IntMatrix, rows)
	for i := range data.matrix {
		data.matrix[i] = make([]int, columns)
		fmt.Fprintf(out, "Рядок %d: ", i+1)
		if err := readValues(in, data.matrix[i]); err != nil {
			return dataSet{}, err
		}
	}
	return data, nil
}

func readValues(in io.Reader, values []int) error {
	for i := range values {
		if _, err := fmt.Fscan(in, &values[i]); err != nil {
			return fmt.Errorf("Очікувалося ціле число: %w", err)
		}
	}
	return nil
}

func printData(out io.Writer, data dataSet) {
	fmt.Fprintln(out, "Масив:", data.array)
	fmt.Fprintln(out, "Матриця:")
	for _, row := range data.matrix {
		fmt.Fprintln(out, row)
	}
}

func run(in *bufio.Reader, out io.Writer) error {
	original, err := readData(in, out)
	if err != nil {
		return err
	}

	direct := original.clone()
	direct.array.Process()
	direct.matrix.Process()
	fmt.Fprintln(out, "\n1а. Прямий виклик методів")
	printData(out, direct)

	abstract := original.clone()
	processors := []Processor{&abstract.array, abstract.matrix}
	for _, processor := range processors {
		processor.Process()
	}
	fmt.Fprintln(out, "\n1б. Виклик через інтерфейс Processor")
	printData(out, abstract)
	return nil
}

func main() {
	console.Run(run)
}
