// Package numberfile writes integer magnitudes and counts odd file values.
package numberfile

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"

	"go-lab-3/internal/fileutil"
)

// WriteAbs creates a text file with one integer magnitude per line.
func WriteAbs(path string, values []int64) error {
	return fileutil.Write(path, func(destination io.Writer) error {
		writer := bufio.NewWriter(destination)
		for _, signed := range values {
			value := uint64(signed)
			if signed < 0 {
				value = uint64(-(signed + 1)) + 1
			}
			if _, err := fmt.Fprintln(writer, value); err != nil {
				return err
			}
		}
		return writer.Flush()
	})
}

// CountOdd reads the file and counts the odd magnitudes it contains.
func CountOdd(path string) (int, error) {
	file, err := os.Open(path)
	if err != nil {
		return 0, fmt.Errorf("Відкриття %s: %w", path, err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanWords)
	count, position := 0, 0
	for scanner.Scan() {
		position++
		value, err := strconv.ParseUint(scanner.Text(), 10, 64)
		if err != nil {
			return 0, fmt.Errorf("Компонента № %d у %s: %w", position, path, err)
		}
		if value%2 != 0 {
			count++
		}
	}
	if err := scanner.Err(); err != nil {
		return 0, fmt.Errorf("Читання %s: %w", path, err)
	}
	if position == 0 {
		return 0, errors.New("Файл не містить числових компонент.")
	}
	return count, nil
}
