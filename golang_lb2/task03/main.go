package main

import (
	"bufio"
	"fmt"
	"io"
	"math"

	"go-lab-2/internal/console"
)

type filler interface {
	fill([]float64) ([][]float64, error)
}

type diagonalZigzag struct{}

func (diagonalZigzag) fill(bases []float64) ([][]float64, error) {
	n := len(bases)
	matrix := make([][]float64, n)
	for i := range matrix {
		matrix[i] = make([]float64, n)
	}

	index := 0
	for diagonal := 0; diagonal < 2*n-1; diagonal++ {
		offset := n - 1 - diagonal
		first := max(0, -offset)
		last := min(n-1, n-1-offset)
		for position := 0; position <= last-first; position++ {
			row := first + position
			if diagonal%2 == 1 {
				row = last - position
			}
			value := math.Pow(bases[index%n], float64(index/n+1))
			if math.IsInf(value, 0) {
				return nil, fmt.Errorf("Степінь виходить за межі float64.")
			}
			matrix[row][row+offset] = value
			index++
		}
	}
	return matrix, nil
}

func printMatrix(out io.Writer, matrix [][]float64) {
	fmt.Fprintln(out, "Матриця:")
	for _, row := range matrix {
		for _, value := range row {
			fmt.Fprintf(out, " %10.6g", value)
		}
		fmt.Fprintln(out)
	}
}

func run(in *bufio.Reader, out io.Writer) error {
	fmt.Fprint(out, "Порядок матриці n: ")
	n, err := console.IntRange(in, 1, 50)
	if err != nil {
		return err
	}
	fmt.Fprint(out, "Введіть n чисел b: ")
	bases, err := console.Floats(in, n)
	if err != nil {
		return err
	}
	var strategy filler = diagonalZigzag{}
	matrix, err := strategy.fill(bases)
	if err != nil {
		return err
	}
	printMatrix(out, matrix)
	return nil
}

func main() {
	console.Run(run)
}
