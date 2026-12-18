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

func draw_green_column(grid []string, x int, endOne int, endTwo int) []string {
	smaller := min(endOne, endTwo)
	larger := max(endOne, endTwo)
	for y := smaller + 1; y < larger; y++ {
		b := []byte(grid[y])
		b[x] = 'X'
		grid[y] = string(b)
	}

	return grid
}

func draw_green_row(grid []string, y int, endOne int, endTwo int) []string {
	smaller := min(endOne, endTwo)
	larger := max(endOne, endTwo)
	b := []byte(grid[y])
	for x := smaller + 1; x < larger; x++ {
	  b[x] = 'X'
	}
	grid[y] = string(b)

	return grid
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

	maxX := 0
	maxY := 0
	for _, pt := range points {
		if pt.x > maxX {
			maxX = pt.x
		}
		if pt.y > maxY {
			maxY = pt.y
		}
	}

	grid := make([]string, 0, maxY + 2)
	newStr := strings.Repeat(".", maxX + 2)
	for y := 0; y < maxY + 2; y++ {
		grid = append(grid, newStr)
	}

	//for _, ln := range grid {
		//fmt.Println(ln)
	//}

	for _, pt := range points {
		y := pt.y
		x := pt.x

		b := []byte(grid[y])
		b[x] = '#'
		grid[y] = string(b)
	}

	//for _, ln := range grid {
		//fmt.Println(ln)
	//}

	var prevPoint Point

	loop_iteration := func(prevPoint Point, pt Point) {
		fmt.Println("prevPoint=", prevPoint, "pt=", pt)

		if pt.x == prevPoint.x {
			fmt.Println("drawing green column at", pt.x)
			grid = draw_green_column(grid, pt.x, pt.y, prevPoint.y) 
		} else if pt.y == prevPoint.y {
			fmt.Println("drawing green row at", pt.y)
			grid = draw_green_row(grid, pt.y, pt.x, prevPoint.x) 
		}
	}

	for i, pt := range points {
		if i == 0 {
			prevPoint = pt
		} else {
			loop_iteration(prevPoint, pt)
			prevPoint = pt
		}
	}
	loop_iteration(prevPoint, points[0])

	for _, ln := range grid {
		fmt.Println(ln)
	}

}
