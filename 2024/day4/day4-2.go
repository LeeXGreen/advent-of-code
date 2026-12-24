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

func extract_string_in_x_shape(lines []string, x, y int) (string, string) {
	if y == 0 || x == 0 || y == len(lines)-1 || x == len(lines[0])-1 {
		return "", ""
	}

	center := rune(lines[y][x])

	ul := rune(lines[y-1][x-1])
	dr := rune(lines[y+1][x+1])

	ur := rune(lines[y-1][x+1])
	dl := rune(lines[y+1][x-1])

	runesOne := []rune{ul, center, dr}
	runesTwo := []rune{dl, center, ur}

	return string(runesOne), string(runesTwo)
}

func find_xmas(lines []string) int {
	maxY := len(lines)
	maxX := len(lines[0])

	numFound := 0

	for y := 0; y < maxY; y++ {
		for x := 0; x < maxX; x++ {
		    thisChar := rune(lines[y][x])
			if thisChar == 'A' {
				strOne, strTwo := extract_string_in_x_shape(lines, x, y)
				if (strOne == "MAS" || strOne == "SAM") && (strTwo == "MAS" || strTwo == "SAM") {
					numFound++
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
