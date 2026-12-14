package main

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"go-lab-3/internal/console"
	"go-lab-3/internal/employees"
)

const path = "employees.csv"

var original = []employees.Employee{
	{Surname: "Коваль", GivenName: "Олена", Patronymic: "Ігорівна",
		Position: "Інженерка", BirthYear: 1996, Salary: 25000},
	{Surname: "Мельник", GivenName: "Андрій", Patronymic: "Петрович",
		Position: "Аналітик", BirthYear: 1994, Salary: 28400},
	{Surname: "Романенко", GivenName: "Ірина", Patronymic: "Олегівна",
		Position: "Бухгалтерка", BirthYear: 1998, Salary: 22150},
}

func printFile(out io.Writer, title string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	fmt.Fprintln(out, title)
	_, err = fmt.Fprint(out, string(data))
	return err
}

func nextLine(scanner *bufio.Scanner) (string, error) {
	if scanner.Scan() {
		return scanner.Text(), nil
	}
	if err := scanner.Err(); err != nil {
		return "", err
	}
	return "", io.ErrUnexpectedEOF
}

func readAdditional(scanner *bufio.Scanner, out io.Writer) ([]employees.Employee, error) {
	fmt.Fprint(out, "Кількість нових записів K: ")
	line, err := nextLine(scanner)
	if err != nil {
		return nil, err
	}
	k, err := strconv.Atoi(strings.TrimSpace(line))
	if err != nil || k < 0 || k > 10000 {
		return nil, fmt.Errorf("K має бути цілим числом від 0 до 10000.")
	}
	result := make([]employees.Employee, k)
	if k > 0 {
		fmt.Fprintln(out, "Поля: прізвище; ім’я; по батькові; посада; рік; зарплата.")
	}
	for i := range result {
		fmt.Fprintf(out, "Новий запис %d: ", i+1)
		line, err := nextLine(scanner)
		if err != nil {
			return nil, err
		}
		parser := csv.NewReader(strings.NewReader(line))
		parser.Comma = ';'
		fields, err := parser.Read()
		if err != nil {
			return nil, fmt.Errorf("Запис № %d: %w", i+1, err)
		}
		result[i], err = employees.Decode(fields)
		if err != nil {
			return nil, fmt.Errorf("Запис № %d: %w", i+1, err)
		}
	}
	return result, nil
}

func run(in *bufio.Reader, out io.Writer) error {
	if err := employees.Write(path, original); err != nil {
		return err
	}
	if err := printFile(out, "Початковий вміст employees.csv:"); err != nil {
		return err
	}
	scanner := bufio.NewScanner(in)
	fmt.Fprint(out, "Прізвище для видалення: ")
	surname, err := nextLine(scanner)
	if err != nil {
		return err
	}
	removed, err := employees.DeleteSurname(path, surname)
	if err != nil {
		return err
	}
	if removed {
		fmt.Fprintln(out, "Запис видалено.")
	} else {
		fmt.Fprintln(out, "Запис із таким прізвищем не знайдено.")
	}
	additional, err := readAdditional(scanner, out)
	if err != nil {
		return err
	}
	if err := employees.Append(path, additional); err != nil {
		return err
	}
	fmt.Fprintf(out, "Додано записів: %d\n", len(additional))
	return printFile(out, "Змінений вміст employees.csv:")
}

func main() {
	console.Run(run)
}
