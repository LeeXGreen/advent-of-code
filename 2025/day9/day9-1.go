package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

type Point struct {
	x int
	y int
}

func makePoints(lines []string) []Point {
	points := make([]Point, 0, len(lines))
	for _, line := range lines {
		parts := strings.Split(line, ",")

		if len(parts) > 1 {
			xStr := parts[0]
			x, err := strconv.Atoi(xStr)
			if err != nil {
				fmt.Println("Conversion error:", err)
			}

			yStr := parts[1]
			y, err := strconv.Atoi(yStr)
			if err != nil {
				fmt.Println("Conversion error:", err)
			}

			points = append(points, Point{x: x, y: y})
		}
	}

	return points
}

func absInt(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func rectangleArea(a Point, b Point) int {
	xLen := absInt(a.x - b.x) + 1
	yLen := absInt(a.y - b.y) + 1
	return xLen * yLen
}

func main() {
	fn := os.Args[1]

	// 1. Open the file
	file, err := os.Open(fn)
	if err != nil {
		log.Fatal(err)
	}
	// Ensure the file closes when the function exits
	defer file.Close()

	// 2. Create a new Scanner
	scanner := bufio.NewScanner(file)

	lines := make([]string, 0)
	for scanner.Scan() {
		line := scanner.Text() // Get the line as a string (newline stripped)
		lines = append(lines, line)
	}
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	points := makePoints(lines)
	fmt.Printf("%+v\n", points)

	maxSeen := 0

	for i := 0; i < len(points); i++ {
		firstPoint := points[i]
		for j := i + 1; j < len(points); j++ {
			secondPoint := points[j]

			rectArea := rectangleArea(firstPoint, secondPoint)
			if rectArea > maxSeen {
				maxSeen = rectArea
			}
		}
	}

	fmt.Println("brute force max area:", maxSeen)
}
