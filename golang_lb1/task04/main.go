package main

import (
	"bufio"
	"fmt"
	"io"
	"strconv"

	"go-lab-1/internal/console"
)

func removeMin(values []int64) (int64, []int64) {
	minimum := 0
	for i, value := range values {
		if value < values[minimum] {
			minimum = i
		}
	}
	value := values[minimum]
	return value, append(values[:minimum], values[minimum+1:]...)
}

func rotateRight(values []int64, steps uint64) []int64 {
	if len(values) == 0 {
		return values
	}
	k := int(steps % uint64(len(values)))
	cut := len(values) - k
	rotated := make([]int64, len(values))
	copy(rotated, values[cut:])
	copy(rotated[k:], values[:cut])
	return rotated
}

func firstNegative(values []int64) (int, int64, bool) {
	for i, value := range values {
		if value < 0 {
			return i + 1, value, true
		}
	}
	return 0, 0, false
}

func run(in *bufio.Reader, out io.Writer) error {
	fmt.Fprint(out, "Кількість елементів масиву: ")
	count, err := console.IntRange(in, 1, 10000)
	if err != nil {
		return err
	}
	fmt.Fprint(out, "Елементи масиву: ")
	values, err := console.Ints(in, count)
	if err != nil {
		return err
	}
	minimum, values := removeMin(values)
	fmt.Fprintf(out, "Видалено мінімум %d: %v\n", minimum, values)

	fmt.Fprint(out, "Кількість нових елементів K: ")
	k, err := console.IntRange(in, 0, 10000)
	if err != nil {
		return err
	}
	if k > 0 {
		fmt.Fprint(out, "Нові елементи: ")
		extra, err := console.Ints(in, k)
		if err != nil {
			return err
		}
		values = append(values, extra...)
	}
	fmt.Fprintln(out, "Після додавання:", values)

	fmt.Fprint(out, "Кількість позицій зсуву M: ")
	var token string
	if _, err := fmt.Fscan(in, &token); err != nil {
		return fmt.Errorf("Введіть кількість позицій зсуву.")
	}
	steps, err := strconv.ParseUint(token, 10, 64)
	if err != nil {
		return fmt.Errorf("Кількість позицій має бути невід’ємним цілим числом.")
	}
	values = rotateRight(values, steps)
	fmt.Fprintln(out, "Після циклічного зсуву вправо:", values)
	if position, value, found := firstNegative(values); found {
		fmt.Fprintf(out, "Перше від’ємне: %d, позиція %d.\n", value, position)
	} else {
		fmt.Fprintln(out, "Від’ємних елементів немає.")
	}
	return nil
}

func main() {
	console.Run(run)
}
