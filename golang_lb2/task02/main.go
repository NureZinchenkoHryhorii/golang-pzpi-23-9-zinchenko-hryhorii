package main

import (
	"bufio"
	"fmt"
	"io"
	"math"

	"go-lab-2/internal/console"
)

type expression struct {
	hST, square, fourth, h11, result float64
}

func h(a, b float64) float64 {
	d := a - b
	return a/(1+b*b) + b/(1+a*a) - d*d*d
}

func (e *expression) evaluate(s, t *float64) error {
	x, y := *s, *t
	e.hST = h(x, y)
	second := h(x-y, x*y)
	fourthBase := h(x-y, x+y)
	e.square = second * second
	fourthPower := fourthBase * fourthBase
	e.fourth = fourthPower * fourthPower
	e.h11 = h(1, 1)
	e.result = e.hST + (math.Max(e.square, e.fourth) + e.h11)
	if math.IsNaN(e.result) || math.IsInf(e.result, 0) {
		return fmt.Errorf("Результат не подається скінченним числом float64.")
	}
	return nil
}

func run(in *bufio.Reader, out io.Writer) error {
	fmt.Fprint(out, "Введіть дійсні числа s і t: ")
	args, err := console.Floats(in, 2)
	if err != nil {
		return err
	}
	s, t := args[0], args[1]
	var e expression
	if err := e.evaluate(&s, &t); err != nil {
		return err
	}
	fmt.Fprintf(out, "H(s, t) = %.8g\n", e.hST)
	fmt.Fprintf(out, "H(s−t, s*t)^2 = %.8g\n", e.square)
	fmt.Fprintf(out, "H(s−t, s+t)^4 = %.8g\n", e.fourth)
	fmt.Fprintf(out, "H(1, 1) = %.8g\n", e.h11)
	fmt.Fprintf(out, "Значення виразу = %.10g\n", e.result)
	return nil
}

func main() {
	console.Run(run)
}
