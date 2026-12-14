package main

import (
	"fmt"
	"math"
)

func main() {
	var ax, ay, bx, by float64
	fmt.Print("Введіть координати точки A (x y): ")
	if _, err := fmt.Scan(&ax, &ay); err != nil {
		fmt.Println("Потрібно ввести дві дійсні координати.")
		return
	}
	fmt.Print("Введіть координати точки B (x y): ")
	if _, err := fmt.Scan(&bx, &by); err != nil {
		fmt.Println("Потрібно ввести дві дійсні координати.")
		return
	}

	for _, coordinate := range []float64{ax, ay, bx, by} {
		if math.IsNaN(coordinate) || math.IsInf(coordinate, 0) {
			fmt.Println("Координати мають бути скінченними числами.")
			return
		}
	}

	distanceA := math.Hypot(ax, ay)
	distanceB := math.Hypot(bx, by)
	if distanceA < distanceB {
		fmt.Println("Точка A ближче до початку координат.")
	} else if distanceB < distanceA {
		fmt.Println("Точка B ближче до початку координат.")
	} else {
		fmt.Println("Точки A і B рівновіддалені від початку координат.")
	}
}
