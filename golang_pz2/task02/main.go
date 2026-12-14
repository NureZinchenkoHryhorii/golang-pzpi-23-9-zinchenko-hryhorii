package main

import (
	"bufio"
	"fmt"
	"io"
	"math"

	"go-practical-2/internal/console"
)

func showStudents(out io.Writer, students [2]Student) error {
	for _, student := range students {
		fmt.Fprint(out, "\nДата за замовчуванням — ")
		if err := printStudent(out, student); err != nil {
			return err
		}
		// Задаємо дату явно: день, коли особі виповнилося 18 років.
		date := student.BirthDate.AddDate(18, 0, 0)
		fmt.Fprintf(out, "Задана дата %s — ", date.Format("2006-01-02"))
		if err := printStudent(out, student, date); err != nil {
			return err
		}

		values := student.Values
		fmt.Fprintf(out, "Числа: %v\n", values)
		fmt.Fprintln(out, "Максимум:", maximum(values[0], values[1:]...))
		fmt.Fprintln(out, "Усього чисел:", student.NumberList.Count())
		fmt.Fprintln(out, "Від’ємних чисел:", student.Count())
	}
	fmt.Fprintln(out, "\nЯвний виклик maximum(-7, -3, -5):", maximum(-7, -3, -5))
	return nil
}

func showRoot(out io.Writer) error {
	f := EquationFunc(func(x float64) float64 {
		return 3*math.Sin(math.Sqrt(x)) + 0.35*x - 3.8
	})
	derivative := func(x float64) float64 {
		return 3*math.Cos(math.Sqrt(x))/(2*math.Sqrt(x)) + 0.35
	}

	const a, b, eps = 2.0, 3.0, 1e-10
	root, steps, err := newton(&f, derivative, a, b, eps)
	if err != nil {
		return err
	}

	fmt.Fprintln(out, "\nРівняння: 3 sin(√x) + 0,35x − 3,8 = 0")
	fmt.Fprintln(out, "Метод Ньютона, відрізок [2; 3]")
	fmt.Fprintf(out, "Корінь: %.10f\n", root)
	fmt.Fprintf(out, "Корінь до 4 знаків: %.4f\n", root)
	fmt.Fprintf(out, "Кількість ітерацій: %d\n", steps)
	fmt.Fprintf(out, "Нев’язка |f(x)|: %.3e\n", math.Abs(f.Value(root)))
	return nil
}

func run(in *bufio.Reader, out io.Writer) error {
	students, err := readStudents(in, out)
	if err != nil {
		return err
	}
	if err := showStudents(out, students); err != nil {
		return err
	}
	return showRoot(out)
}

func main() {
	console.Run(run)
}
