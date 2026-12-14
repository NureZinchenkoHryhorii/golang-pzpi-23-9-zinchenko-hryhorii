package roots

import (
	"fmt"
	"math"
	"sync"

	"go-lab-3/internal/safe"
)

// Result stores one approximation and its metrics.
type Result struct {
	Method      string
	Bracket     Interval
	X, Residual float64
	Iterations  int
}

type method struct {
	name string
	run  func(Interval) (approximation, error)
}

type response struct {
	index  int
	result Result
	err    error
}

// Compare scans the search interval and runs both methods for each bracket.
func Compare(f, derivative func(float64) float64, search Interval,
	parts int, eps float64,
) ([]Result, error) {
	if f == nil || derivative == nil || !finite(search.Left) ||
		!finite(search.Right) || !finite(search.Right-search.Left) ||
		search.Left >= search.Right || parts < 1 || !finite(eps) || eps <= 0 {
		return nil, fmt.Errorf("Некоректні параметри пошуку коренів.")
	}
	brackets, err := scan(f, search.Left, search.Right, parts)
	if err != nil {
		return nil, err
	}
	if len(brackets) == 0 {
		return nil, fmt.Errorf("Сканування не локалізувало коренів.")
	}
	methods := []method{
		{"Дихотомія", func(i Interval) (approximation, error) { return bisect(f, i, eps) }},
		{"Ньютон", func(i Interval) (approximation, error) { return newton(f, derivative, i, eps) }},
	}
	return refine(f, brackets, methods)
}

func refine(f func(float64) float64, brackets []Interval, methods []method) ([]Result, error) {
	count := len(brackets) * len(methods)
	completed := make(chan response, count)
	var workers sync.WaitGroup
	workers.Add(count)
	for i, bracket := range brackets {
		for j, m := range methods {
			index := i*len(methods) + j
			go func(index int, bracket Interval, m method) {
				defer workers.Done()
				result := Result{Method: m.name, Bracket: bracket}
				err := safe.Run(func() error {
					value, err := m.run(bracket)
					if err != nil {
						return err
					}
					result.X, result.Iterations = value.x, value.iterations
					result.Residual = math.Abs(f(value.x))
					return nil
				})
				completed <- response{index, result, err}
			}(index, bracket, m)
		}
	}
	go func() {
		workers.Wait()
		close(completed)
	}()

	results := make([]Result, count)
	errors := make([]error, count)
	for reply := range completed {
		results[reply.index] = reply.result
		errors[reply.index] = reply.err
	}
	for i, err := range errors {
		if err != nil {
			return nil, fmt.Errorf("%s: %w", results[i].Method, err)
		}
	}
	return results, nil
}
