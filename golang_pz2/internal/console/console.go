package console

import (
	"bufio"
	"fmt"
	"io"
	"os"
)

func Run(run func(*bufio.Reader, io.Writer) error) {
	reader := bufio.NewReader(os.Stdin)
	if err := guarded(func() error { return run(reader, os.Stdout) }); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func guarded(run func() error) (err error) {
	defer func() {
		if reason := recover(); reason != nil {
			err = fmt.Errorf("Помилка виконання: %v", reason)
		}
	}()
	return run()
}
