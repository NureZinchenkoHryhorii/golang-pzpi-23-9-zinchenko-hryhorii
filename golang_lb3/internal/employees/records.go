// Package employees reads and updates a text file of employee records.
package employees

import (
	"encoding/csv"
	"fmt"
	"io"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"

	"go-lab-3/internal/fileutil"
)

// Employee is one row of the employee file.
type Employee struct {
	Surname, GivenName, Patronymic, Position string
	BirthYear                                int
	Salary                                   float64
}

var header = []string{
	"Прізвище", "Ім’я", "По батькові", "Посада", "Рік народження", "Зарплата",
}

// Decode validates and decodes one six-column row.
func Decode(row []string) (Employee, error) {
	if len(row) != len(header) {
		return Employee{}, fmt.Errorf("Очікувалося %d полів.", len(header))
	}
	surname := strings.TrimSpace(row[0])
	given := strings.TrimSpace(row[1])
	patronymic := strings.TrimSpace(row[2])
	position := strings.TrimSpace(row[3])
	if surname == "" || given == "" || patronymic == "" || position == "" {
		return Employee{}, fmt.Errorf("ПІБ та посада мають бути заповнені.")
	}
	year, err := strconv.Atoi(strings.TrimSpace(row[4]))
	if err != nil || year < 1 || year > 9999 {
		return Employee{}, fmt.Errorf("Некоректний рік народження.")
	}
	salaryText := strings.ReplaceAll(strings.TrimSpace(row[5]), ",", ".")
	salary, err := strconv.ParseFloat(salaryText, 64)
	if err != nil || salary < 0 || math.IsNaN(salary) || math.IsInf(salary, 0) {
		return Employee{}, fmt.Errorf("Зарплата має бути скінченним невід’ємним числом.")
	}
	return Employee{surname, given, patronymic, position, year, salary}, nil
}

func (e Employee) fields() []string {
	return []string{e.Surname, e.GivenName, e.Patronymic, e.Position,
		strconv.Itoa(e.BirthYear), strconv.FormatFloat(e.Salary, 'f', -1, 64)}
}

// Read returns the employee rows in file order.
func Read(path string) ([]Employee, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("Відкриття %s: %w", path, err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.Comma = ';'
	reader.FieldsPerRecord = len(header)
	first, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("Заголовок %s: %w", path, err)
	}
	if !slices.Equal(first, header) {
		return nil, fmt.Errorf("Некоректний заголовок %s.", path)
	}
	var records []Employee
	for row := 2; ; row++ {
		fields, err := reader.Read()
		if err == io.EOF {
			return records, nil
		}
		if err != nil {
			return nil, fmt.Errorf("Рядок %d: %w", row, err)
		}
		record, err := Decode(fields)
		if err != nil {
			return nil, fmt.Errorf("Рядок %d: %w", row, err)
		}
		records = append(records, record)
	}
}

// Write replaces the file with a header and the supplied employee rows.
func Write(path string, records []Employee) error {
	rows := [][]string{header}
	for i, record := range records {
		fields := record.fields()
		if _, err := Decode(fields); err != nil {
			return fmt.Errorf("Запис № %d: %w", i+1, err)
		}
		rows = append(rows, fields)
	}
	return fileutil.Write(path, func(destination io.Writer) error {
		writer := csv.NewWriter(destination)
		writer.Comma = ';'
		return writer.WriteAll(rows)
	})
}
