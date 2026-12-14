// Package fileutil contains common file handling functions.
package fileutil

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// Write replaces a file after completing the write to a temporary file.
func Write(path string, contents func(io.Writer) error) error {
	file, err := os.CreateTemp(filepath.Dir(path), ".lab3-*")
	if err != nil {
		return fmt.Errorf("Створення тимчасового файлу: %w", err)
	}
	defer os.Remove(file.Name())
	defer file.Close()

	if err := contents(file); err != nil {
		return fmt.Errorf("Запис у %s: %w", path, err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("Закриття %s: %w", path, err)
	}
	if err := os.Rename(file.Name(), path); err != nil {
		return fmt.Errorf("Заміна %s: %w", path, err)
	}
	return nil
}
