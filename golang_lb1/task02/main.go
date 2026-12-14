package main

import (
	"bufio"
	"fmt"
	"io"

	"go-lab-1/internal/console"
)

func run(in *bufio.Reader, out io.Writer) error {
	digits := map[int]int{
		0: 0, 1: 1, 2: 4, 3: 9, 4: 6,
		5: 5, 6: 6, 7: 9, 8: 4, 9: 1,
	}
	fmt.Fprint(out, "Введіть останню цифру числа: ")
	digit, err := console.IntRange(in, 0, 9)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "Остання цифра квадрата: %d\n", digits[digit])
	return nil
}

func main() {
	console.Run(run)
}
