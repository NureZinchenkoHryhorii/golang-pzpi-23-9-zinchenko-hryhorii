package main

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"go-lab-1/internal/console"
)

type date struct {
	day   int
	month string
	year  int
}

var months = map[string]time.Month{
	"січень": time.January, "лютий": time.February, "березень": time.March,
	"квітень": time.April, "травень": time.May, "червень": time.June,
	"липень": time.July, "серпень": time.August, "вересень": time.September,
	"жовтень": time.October, "листопад": time.November, "грудень": time.December,
}

func parseDate(line string) (date, error) {
	parts := strings.Fields(line)
	if len(parts) != 3 {
		return date{}, fmt.Errorf("Очікувалася дата у форматі день місяць рік.")
	}
	name := strings.ToLower(parts[1])
	month, known := months[name]
	day, dayErr := strconv.Atoi(parts[0])
	year, yearErr := strconv.Atoi(parts[2])
	if !known || dayErr != nil || yearErr != nil ||
		year < 1 || year > 9999 || day < 1 || day > 31 {
		return date{}, fmt.Errorf("Некоректна дата.")
	}
	if time.Date(year, month, day, 0, 0, 0, 0, time.UTC).Day() != day {
		return date{}, fmt.Errorf("Такого дня в зазначеному місяці немає.")
	}
	return date{day, name, year}, nil
}

func readLine(in *bufio.Scanner) (string, error) {
	if in.Scan() {
		return in.Text(), nil
	}
	if err := in.Err(); err != nil {
		return "", err
	}
	return "", io.ErrUnexpectedEOF
}

func readNumber(in *bufio.Scanner, max int) (int, error) {
	line, err := readLine(in)
	if err != nil {
		return 0, err
	}
	n, err := strconv.Atoi(strings.TrimSpace(line))
	if err != nil || n < 1 || n > max {
		return 0, fmt.Errorf("Очікувалося ціле число від 1 до %d.", max)
	}
	return n, nil
}

func readDates(in *bufio.Scanner, out io.Writer) ([]date, error) {
	fmt.Fprint(out, "Кількість дат: ")
	count, err := readNumber(in, 1000)
	if err != nil {
		return nil, err
	}
	dates := make([]date, count)
	for i := range dates {
		fmt.Fprintf(out, "Дата %d (день місяць рік): ", i+1)
		line, err := readLine(in)
		if err != nil {
			return nil, err
		}
		dates[i], err = parseDate(line)
		if err != nil {
			return nil, fmt.Errorf("Дата %d: %w", i+1, err)
		}
	}
	return dates, nil
}

func printSummerDates(out io.Writer, dates []date) {
	fmt.Fprintln(out, "Літні дати:")
	found := false
	for _, d := range dates {
		month := months[d.month]
		if month >= time.June && month <= time.August {
			fmt.Fprintf(out, "%02d %s %04d\n", d.day, d.month, d.year)
			found = true
		}
	}
	if !found {
		fmt.Fprintln(out, "Літніх дат немає.")
	}
}

func deleteLine(in *bufio.Scanner, out io.Writer) error {
	fmt.Fprint(out, "Кількість рядків: ")
	count, err := readNumber(in, 1000)
	if err != nil {
		return err
	}
	lines := make([]string, count)
	for i := range lines {
		fmt.Fprintf(out, "Рядок %d: ", i+1)
		lines[i], err = readLine(in)
		if err != nil {
			return err
		}
	}
	fmt.Fprint(out, "Номер рядка для видалення: ")
	position, err := readNumber(in, len(lines))
	if err != nil {
		return err
	}
	index := position - 1
	lines = append(lines[:index], lines[index+1:]...)
	fmt.Fprintln(out, "Рядки після видалення:")
	for i, line := range lines {
		fmt.Fprintf(out, "%d. %s\n", i+1, line)
	}
	if len(lines) == 0 {
		fmt.Fprintln(out, "Масив рядків порожній.")
	}
	return nil
}

func run(in *bufio.Reader, out io.Writer) error {
	scanner := bufio.NewScanner(in)
	dates, err := readDates(scanner, out)
	if err != nil {
		return err
	}
	printSummerDates(out, dates)
	return deleteLine(scanner, out)
}

func main() {
	console.Run(run)
}
