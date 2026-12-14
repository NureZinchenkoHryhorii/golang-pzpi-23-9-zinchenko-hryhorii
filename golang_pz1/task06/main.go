package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

type STUDENT struct {
	NAME  string
	GROUP string
	SES   [5]int
}

func (student STUDENT) gradeSum() int {
	sum := 0
	for _, grade := range student.SES {
		sum += grade
	}
	return sum
}

func (student STUDENT) hasOnlyGoodGrades() bool {
	for _, grade := range student.SES {
		if grade != 4 && grade != 5 {
			return false
		}
	}
	return true
}

func parseStudent(line string) (STUDENT, bool) {
	parts := strings.Split(line, "|")
	if len(parts) != 3 {
		return STUDENT{}, false
	}

	student := STUDENT{
		NAME:  strings.TrimSpace(parts[0]),
		GROUP: strings.TrimSpace(parts[1]),
	}
	grades := strings.Fields(parts[2])
	if student.NAME == "" || student.GROUP == "" ||
		len(grades) != len(student.SES) {
		return STUDENT{}, false
	}

	for i, text := range grades {
		grade, err := strconv.Atoi(text)
		if err != nil || grade < 1 || grade > 5 {
			return STUDENT{}, false
		}
		student.SES[i] = grade
	}
	return student, true
}

func main() {
	var STUD1 [10]STUDENT
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Println("Введіть 10 записів. Формат одного рядка:")
	fmt.Println("Прізвище І. П. | група | п'ять оцінок через пробіл")
	for i := range STUD1 {
		fmt.Printf("Студент %d: ", i+1)
		if !scanner.Scan() {
			fmt.Println("Введення завершилося до отримання 10 записів.")
			return
		}

		student, ok := parseStudent(scanner.Text())
		if !ok {
			fmt.Println("Помилка у форматі запису або оцінках (від 1 до 5).")
			return
		}
		STUD1[i] = student
	}

	sort.SliceStable(STUD1[:], func(i, j int) bool {
		return STUD1[i].gradeSum() < STUD1[j].gradeSum()
	})

	fmt.Println("\nЗаписи за зростанням середнього бала:")
	for _, student := range STUD1 {
		average := float64(student.gradeSum()) / float64(len(student.SES))
		fmt.Printf("%s, %s – %.2f\n", student.NAME, student.GROUP, average)
	}

	fmt.Println("\nСтуденти, які мають лише оцінки 4 і 5:")
	found := false
	for _, student := range STUD1 {
		if student.hasOnlyGoodGrades() {
			fmt.Printf("%s, %s\n", student.NAME, student.GROUP)
			found = true
		}
	}
	if !found {
		fmt.Println("Таких студентів немає.")
	}
}
