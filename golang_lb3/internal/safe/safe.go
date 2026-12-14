// Package safe turns a panic into an error at the boundary of an operation.
package safe

import "fmt"

// Run converts a panic in the current goroutine into an error.
func Run(operation func() error) (err error) {
	defer func() {
		if reason := recover(); reason != nil {
			err = fmt.Errorf("Перехоплено паніку: %v", reason)
		}
	}()
	return operation()
}
