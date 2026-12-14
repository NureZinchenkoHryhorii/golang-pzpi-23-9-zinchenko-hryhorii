package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"

	"go-lab-3/internal/console"
	"go-lab-3/internal/numberfile"
)

func run(in *bufio.Reader, out io.Writer) error {
	fmt.Fprint(out, "Кількість цілих чисел: ")
	n, err := console.Count(in, 1, 100000)
	if err != nil {
		return err
	}
	fmt.Fprint(out, "Введіть числа: ")
	values := make([]int64, n)
	for i := range values {
		var token string
		if _, err := fmt.Fscan(in, &token); err != nil {
			return fmt.Errorf("Очікувалося число № %d.", i+1)
		}
		values[i], err = strconv.ParseInt(token, 10, 64)
		if err != nil {
			return fmt.Errorf("Некоректне ціле число № %d: %w", i+1, err)
		}
	}

	const path = "numbers.txt"
	if err := numberfile.WriteAbs(path, values); err != nil {
		return err
	}
	count, err := numberfile.CountOdd(path)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	fmt.Fprintln(out, "Компоненти файлу numbers.txt:")
	fmt.Fprint(out, string(data))
	fmt.Fprintln(out, "Кількість непарних чисел:", count)
	return nil
}

func main() {
	console.Run(run)
}
