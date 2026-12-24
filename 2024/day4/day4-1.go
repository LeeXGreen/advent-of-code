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

type Direction struct {
	x int
	y int

	name string
}

func all_directions() []Direction {
	directions := make([]Direction, 0, 8)

	// up
	up := Direction{x:0, y:1, name: "up"}
	directions = append(directions, up)
	// down
	down := Direction{x:0, y:-1, name: "down"}
	directions = append(directions, down)
	// left
	left := Direction{x:-1, y:0, name: "left"}
	directions = append(directions, left)
	// right
	right := Direction{x:1, y:0, name: "right"}
	directions = append(directions, right)

	// up-left
	ul := Direction{x:-1, y:-1, name: "up-left"}
	directions = append(directions, ul)
	// down-left
	dl := Direction{x:-1, y:1, name: "down-left"}
	directions = append(directions, dl)
	// up-right
	ur := Direction{x:1, y:-1, name: "up-right"}
	directions = append(directions, ur)
	// down-right
	dr := Direction{x:1, y:1, name: "down-right"}
	directions = append(directions, dr)

	return directions
}

func extract_string(lines []string, x, y int, direction Direction) string {
	length := 4
	extracted := 0

	output := make([]rune, 0, length)

	for extracted < length && y < len(lines) && x < len(lines[0]) && y >= 0 && x >= 0 {
		thisChar := rune(lines[y][x])
		output = append(output, thisChar)

		extracted++

		x += direction.x
		y += direction.y
	}

	return string(output)
}

func find_xmas(lines []string) int {
	maxY := len(lines)
	maxX := len(lines[0])
	dirs := all_directions()

	numFound := 0

	for y := 0; y < maxY; y++ {
		for x := 0; x < maxX; x++ {
		    thisChar := rune(lines[y][x])
			if thisChar == 'X' {
				// determine valid directions based on 
				// x, y, and len(lines), len(lines[0])
				for _, dir := range dirs {
					str := extract_string(lines, x, y, dir)
					if str == "XMAS" {
						numFound++
					}
				}
			}
		}
	}

	return numFound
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

		//fmt.Println(line)
		lines = append(lines, line)
	}
	// 4. Check for errors encountered during scanning
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	total := find_xmas(lines)
	fmt.Println("found", total, "copies of XMAS")
}
