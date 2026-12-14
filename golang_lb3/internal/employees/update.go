package employees

import (
	"fmt"
	"strings"
)

// DeleteSurname removes the first matching surname, ignoring case.
func DeleteSurname(path, surname string) (bool, error) {
	surname = strings.TrimSpace(surname)
	if surname == "" {
		return false, fmt.Errorf("Прізвище не може бути порожнім.")
	}
	records, err := Read(path)
	if err != nil {
		return false, err
	}
	for i, record := range records {
		if strings.EqualFold(record.Surname, surname) {
			records = append(records[:i], records[i+1:]...)
			if err := Write(path, records); err != nil {
				return false, err
			}
			return true, nil
		}
	}
	return false, nil
}

// Append adds the new rows after all existing employee rows.
func Append(path string, additional []Employee) error {
	records, err := Read(path)
	if err != nil {
		return err
	}
	return Write(path, append(records, additional...))
}
