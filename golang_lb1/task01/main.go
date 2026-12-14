package main

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"sort"

	"go-lab-1/internal/console"
)

func run(in *bufio.Reader, out io.Writer) error {
	fmt.Fprint(out, "Введіть три довжини сторін: ")
	sides := make([]float64, 3)
	for i := range sides {
		if _, err := fmt.Fscan(in, &sides[i]); err != nil {
			return fmt.Errorf("Очікувалося три дійсні числа.")
		}
	}
	sort.Float64s(sides)
	a, b, c := sides[0], sides[1], sides[2]
	valid := a > 0 && !math.IsInf(c, 0) && a > c-b
	switch {
	case !valid:
		fmt.Fprintln(out, "Задані довжини не утворюють трикутника.")
	case math.Abs(math.Hypot(a/c, b/c)-1) <= 1e-12:
		fmt.Fprintln(out, "Трикутник прямокутний.")
	default:
		fmt.Fprintln(out, "Трикутник не прямокутний.")
	}
	return nil
}

func main() {
	console.Run(run)
}
