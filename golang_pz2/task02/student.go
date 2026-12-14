package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
)

type Person struct {
	FullName, Address string
	BirthDate         time.Time
}

type NumberList struct {
	Values []int
}

func (list NumberList) Count() int {
	return len(list.Values)
}

type Student struct {
	Person
	NumberList
}

func (student Student) Count() int {
	negative := 0
	for _, value := range student.Values {
		if value < 0 {
			negative++
		}
	}
	return negative
}

func maximum(first int, rest ...int) int {
	result := first
	for _, value := range rest {
		if value > result {
			result = value
		}
	}
	return result
}

func yearsOld(birth, date time.Time) int {
	years := date.Year() - birth.Year()
	if date.Month() < birth.Month() ||
		(date.Month() == birth.Month() && date.Day() < birth.Day()) {
		years--
	}
	return years
}

func printStudent(out io.Writer, student Student, dates ...time.Time) error {
	date := time.Now()
	switch len(dates) {
	case 0:
	case 1:
		date = dates[0]
	default:
		return errors.New("Допускається лише одна дата для обчислення віку.")
	}
	age := yearsOld(student.BirthDate, date)
	if age < 0 {
		return errors.New("Дата розрахунку передує даті народження.")
	}
	name := strings.Fields(student.FullName)
	fmt.Fprintf(out, "%s %s, вік — %d\n", name[0], name[1], age)
	return nil
}

func readStudents(in *bufio.Reader, out io.Writer) ([2]Student, error) {
	var students [2]Student
	scanner := bufio.NewScanner(in)
	fmt.Fprintln(out, "Введіть 2 записи у форматі:")
	fmt.Fprintln(out, "ПІБ | адреса | РРРР-ММ-ДД | цілі числа")
	for i := range students {
		fmt.Fprintf(out, "Студент %d: ", i+1)
		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				return students, fmt.Errorf("Помилка читання запису: %w", err)
			}
			return students, errors.New("Потрібно ввести два записи.")
		}
		student, err := parseStudent(scanner.Text())
		if err != nil {
			return students, fmt.Errorf("Запис %d: %w", i+1, err)
		}
		students[i] = student
	}
	return students, nil
}

func parseStudent(line string) (Student, error) {
	fields := strings.Split(line, "|")
	if len(fields) != 4 {
		return Student{}, errors.New("очікувалося чотири поля, розділені |")
	}
	name, address := strings.TrimSpace(fields[0]), strings.TrimSpace(fields[1])
	if len(strings.Fields(name)) < 3 || address == "" {
		return Student{}, errors.New("введіть ПІБ та адресу")
	}
	birth, err := time.Parse("2006-01-02", strings.TrimSpace(fields[2]))
	if err != nil || yearsOld(birth, time.Now()) < 0 {
		return Student{}, errors.New("перевірте дату народження у форматі РРРР-ММ-ДД")
	}
	numbers := strings.Fields(fields[3])
	if len(numbers) == 0 {
		return Student{}, errors.New("введіть хоча б одне число")
	}
	values := make([]int, len(numbers))
	for i, number := range numbers {
		value, err := strconv.Atoi(number)
		if err != nil {
			return Student{}, fmt.Errorf("значення %q не є цілим числом", number)
		}
		values[i] = value
	}
	return Student{
		Person:     Person{name, address, birth},
		NumberList: NumberList{values},
	}, nil
}
