package main

import (
	"errors"
	"math"
)

type Equation interface {
	Value(float64) float64
}

type EquationFunc func(float64) float64

func (function *EquationFunc) Value(x float64) float64 {
	return (*function)(x)
}

func newton(
	e Equation, derivative func(float64) float64, a, b, eps float64,
) (float64, int, error) {
	if !(a < b && eps > 0) {
		return 0, 0, errors.New("Перевірте межі відрізка й точність.")
	}

	x := a + (b-a)/2
	for step := 0; step < 100; step++ {
		y := e.Value(x)
		if math.Abs(y) <= eps {
			return x, step, nil
		}
		tangent := derivative(x)
		if math.Abs(tangent) < 1e-12 {
			return 0, step, errors.New("Похідна близька до нуля.")
		}
		next := x - y/tangent
		if !(a <= next && next <= b) {
			return 0, step, errors.New("Наближення вийшло за межі відрізка.")
		}
		x = next
	}
	return 0, 100, errors.New("Метод Ньютона не досяг заданої точності.")
}
