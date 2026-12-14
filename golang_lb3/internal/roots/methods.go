package roots

import (
	"fmt"
	"math"
)

const iterationLimit = 200

type approximation struct {
	x          float64
	iterations int
}

func bisect(f func(float64) float64, bracket Interval, eps float64) (approximation, error) {
	left, right := bracket.Left, bracket.Right
	if left == right {
		return approximation{left, 0}, nil
	}
	yLeft := f(left)
	for i := 1; i <= iterationLimit; i++ {
		mid := left + (right-left)/2
		y := f(mid)
		if !finite(y) {
			return approximation{}, fmt.Errorf("Нескінченне значення під час дихотомії.")
		}
		if math.Abs(y) <= eps {
			return approximation{mid, i}, nil
		}
		if mid == left || mid == right {
			break
		}
		if math.Signbit(y) == math.Signbit(yLeft) {
			left, yLeft = mid, y
		} else {
			right = mid
		}
	}
	return approximation{}, fmt.Errorf("Метод дихотомії не досяг заданої точності.")
}

func newton(f, derivative func(float64) float64, bracket Interval, eps float64) (approximation, error) {
	x := bracket.Left + (bracket.Right-bracket.Left)/2
	for i := 0; i <= iterationLimit; i++ {
		y := f(x)
		if !finite(y) {
			return approximation{}, fmt.Errorf("Нескінченне значення під час методу Ньютона.")
		}
		if math.Abs(y) <= eps {
			return approximation{x, i}, nil
		}
		slope := derivative(x)
		if !finite(slope) || slope == 0 {
			return approximation{}, fmt.Errorf("Неприпустиме значення похідної.")
		}
		next := x - y/slope
		if !finite(next) || next < bracket.Left || next > bracket.Right || next == x {
			return approximation{}, fmt.Errorf("Метод Ньютона не може уточнити корінь на відрізку.")
		}
		x = next
	}
	return approximation{}, fmt.Errorf("Метод Ньютона не досяг заданої точності.")
}
