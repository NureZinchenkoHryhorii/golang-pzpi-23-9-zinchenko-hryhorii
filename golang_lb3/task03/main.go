package main

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"strings"

	"go-lab-3/internal/console"
	"go-lab-3/internal/fileutil"
	"go-lab-3/internal/roots"
)

const parts = 20
const eps = 0.00005
const exact = -1.0

func f(x float64) float64 {
	return ((x+1)*x+1)*x + 1
}

func derivative(x float64) float64 {
	return (3*x+2)*x + 1
}

func resultText(search roots.Interval, results []roots.Result) string {
	var out strings.Builder
	fmt.Fprintln(&out, "Рівняння: x³ + x² + x + 1 = 0")
	fmt.Fprintf(&out, "Сканування [%g; %g], крок %.2f, допуск %.5f\n",
		search.Left, search.Right, (search.Right-search.Left)/parts, eps)
	fmt.Fprintf(&out, "Точний корінь: %.0f\n", exact)
	for _, result := range results {
		fmt.Fprintf(&out, "\n%s, локалізація [%.2f; %.2f]\n",
			result.Method, result.Bracket.Left, result.Bracket.Right)
		fmt.Fprintf(&out, "x = %.10f, ітерацій: %d\n", result.X, result.Iterations)
		fmt.Fprintf(&out, "|f(x)| = %.6e, |x − x*| = %.6e\n",
			result.Residual, math.Abs(result.X-exact))
	}
	return out.String()
}

func run(_ *bufio.Reader, out io.Writer) error {
	search := roots.Interval{Left: -2, Right: 1}
	results, err := roots.Compare(f, derivative, search, parts, eps)
	if err != nil {
		return err
	}
	report := resultText(search, results)
	const path = "roots.txt"
	if err := fileutil.Write(path, func(writer io.Writer) error {
		_, err := io.WriteString(writer, report)
		return err
	}); err != nil {
		return err
	}
	fmt.Fprint(out, report)
	fmt.Fprintln(out, "\nРезультати записано у файл roots.txt.")
	return nil
}

func main() {
	console.Run(run)
}
