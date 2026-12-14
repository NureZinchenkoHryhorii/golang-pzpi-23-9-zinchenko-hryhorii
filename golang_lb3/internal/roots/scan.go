// Package roots locates and refines roots with concurrent solvers.
package roots

import (
	"fmt"
	"math"
)

// Interval is a closed interval of root localization.
type Interval struct {
	Left, Right float64
}

func finite(x float64) bool {
	return !math.IsNaN(x) && !math.IsInf(x, 0)
}

func scan(f func(float64) float64, left, right float64, parts int) ([]Interval, error) {
	step := (right - left) / float64(parts)
	var brackets []Interval
	previousX, previousY := left, f(left)
	if !finite(previousY) {
		return nil, fmt.Errorf("Функція не скінченна при x = %.8g.", left)
	}
	if previousY == 0 {
		brackets = append(brackets, Interval{left, left})
	}
	for i := 1; i <= parts; i++ {
		x := left + float64(i)*step
		if i == parts {
			x = right
		}
		y := f(x)
		if !finite(y) {
			return nil, fmt.Errorf("Функція не скінченна при x = %.8g.", x)
		}
		switch {
		case y == 0:
			brackets = append(brackets, Interval{x, x})
		case previousY != 0 && math.Signbit(previousY) != math.Signbit(y):
			brackets = append(brackets, Interval{previousX, x})
		}
		previousX, previousY = x, y
	}
	return brackets, nil
}
