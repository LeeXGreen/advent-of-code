package main

import (
	"bufio"
	//"cmp"
	"fmt"
	"log"
	"os"
	//"slices"
	//"regexp"
	//"strconv"
	//"strings"
)

type Direction int

const (
	North Direction = iota
	East
	South
	West
)

type Pair struct {
	x int
	y int
}

func find_guard(lines []string) (int, int) {
	for y := 0; y < len(lines); y++ {
		for x := 0; x < len(lines[y]); x++ {
			thisChar := rune(lines[y][x])

			if thisChar == '^' {
				return x, y
			}
		}
	}

	panic("guard not found?")
}

func apply_direction(x, y int, dir Direction) (int, int) {
	switch dir {
	case North:
		return x, y - 1
	case East:
		return x + 1, y
	case South:
		return x, y + 1
	case West:
		return x - 1, y
	}

	panic("invalid direction")
}

func turn_right(dir Direction) Direction {
	switch dir {
	case North:
		return East
	case East:
		return South
	case South:
		return West
	case West:
		return North
	}

	panic("invalid direction")
}

func obstacle_in_front_of_us(x, y int, dir Direction, lines []string) bool {
	nextX, nextY := apply_direction(x, y, dir)
	if 0 <= nextX && 0 <= nextY && nextX < len(lines[0]) && nextY < len(lines) {
		if rune(lines[nextY][nextX]) == '#' {
			return true
		} else {
			return false
		}
	} else {
		return false
	}
}

func main() {
	// 1. Open the file
	fn := os.Args[1]
	file, err := os.Open(fn)
	if err != nil {
		log.Fatal(err)
	}
	// Ensure the file closes when the function exits
	defer file.Close()

	// 2. Create a new Scanner
	scanner := bufio.NewScanner(file)

	lines := make([]string, 0)

	// 3. Loop through each line
	for scanner.Scan() {
		line := scanner.Text() // Get the line as a string (newline stripped)

		lines = append(lines, line)
	}
	// 4. Check for errors encountered during scanning
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	guardX, guardY := find_guard(lines)
	dir := North
	visited := make(map[int]map[int]bool, 0)
	sum := 0

	for 0 <= guardX && 0 <= guardY && guardX < len(lines[0]) && guardY < len(lines) {
		_, ok := visited[guardX]
		if !ok {
			visited[guardX] = make(map[int]bool, 0)
		}
		visited[guardX][guardY] = true

		// once we have an obstacle in front of us, turn right
		if obstacle_in_front_of_us(guardX, guardY, dir, lines) {
			dir = turn_right(dir)
		} else {
			// walk forward until there is an obstacle in front of us
			guardX, guardY = apply_direction(guardX, guardY, dir)
		}
	}

	var visitedYMap map[int]bool

	for _, visitedYMap = range visited {
		for _, _ = range visitedYMap {
			sum++
		}
	}

	fmt.Println("touched", sum, "unique squares")
}
