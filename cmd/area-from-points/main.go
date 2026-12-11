package main

import (
	"fmt"

	"github.com/prockofiev/area-from-points"
)

func main() {
	var points []area.Point

	var cnt int
	fmt.Print("Введите количество точек: ")
	fmt.Scan(&cnt)
	var x, y float64
	for i := 0; i < cnt; i++ {
		fmt.Print("Введите X: ")
		fmt.Scan(&x)
		fmt.Print("Введите Y: ")
		fmt.Scan(&y)
		points = append(points, area.Point{X: x, Y: y})
	}
	fmt.Println(area.Area(points))
}
