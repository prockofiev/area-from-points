package area

type Point struct {
	X float64
	Y float64
}

func Area(points []Point) float64 {
	var area float64

	for i := range points {
		j := (i + 1) % len(points)
		area += points[i].X*points[j].Y - points[j].X*points[i].Y
	}

	if area < 0 {
		area = -area
	}
	return area / 2
}
