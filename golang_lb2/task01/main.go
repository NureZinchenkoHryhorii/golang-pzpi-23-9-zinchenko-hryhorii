package main

import (
	"bufio"
	"fmt"
	"io"

	"go-lab-2/internal/console"
)

func readSequence(in *bufio.Reader, out io.Writer) ([]float64, error) {
	fmt.Fprint(out, "Кількість чисел: ")
	n, err := console.IntRange(in, 1, 100000)
	if err != nil {
		return nil, err
	}
	fmt.Fprint(out, "Введіть елементи: ")
	return console.Floats(in, n)
}

func filterInterval(values []float64, c, d float64) []float64 {
	var result []float64
	for _, value := range values {
		if c <= value && value <= d {
			result = append(result, value)
		}
	}
	return result
}

func printSequence(out io.Writer, values []float64) {
	if len(values) == 0 {
		fmt.Fprintln(out, "На відрізку немає елементів послідовності.")
		return
	}
	fmt.Fprintln(out, "Елементи відрізка:", values)
}

func run(in *bufio.Reader, out io.Writer) error {
	values, err := readSequence(in, out)
	if err != nil {
		return err
	}
	fmt.Fprint(out, "Введіть межі c і d: ")
	bounds, err := console.Floats(in, 2)
	if err != nil {
		return err
	}
	c, d := bounds[0], bounds[1]
	if c > d {
		return fmt.Errorf("Ліва межа c має бути не більшою за d.")
	}
	printSequence(out, filterInterval(values, c, d))
	return nil
}

func main() {
	console.Run(run)
}
