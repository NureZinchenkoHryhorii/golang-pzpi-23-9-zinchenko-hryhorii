package main

import (
	"fmt"
	"io"
	"math"
	"os"
)

const a, b = 1.0, 2.0

func value(x, y float64) float64 {
	if x+y <= 1 {
		return math.Pow(a, x) + math.Pow(b, y)
	}
	return a*a*x + math.Log(b*x*y)
}

func showTable(out io.Writer) {
	const first, last = 10, 20
	fmt.Fprint(out, " x / y |")
	for j := first; j <= last; j += 2 {
		fmt.Fprintf(out, " %9.1f", float64(j)/10)
	}
	fmt.Fprintln(out)
	for i := first; i <= last; i++ {
		x := float64(i) / 10
		fmt.Fprintf(out, "%6.1f |", x)
		for j := first; j <= last; j += 2 {
			y := float64(j) / 10
			fmt.Fprintf(out, " %9.5f", value(x, y))
		}
		fmt.Fprintln(out)
	}
}

func main() {
	showTable(os.Stdout)
}
