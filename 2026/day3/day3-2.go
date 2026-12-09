package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func rotated_square_located_at(lines []string, top, bottom, left, right, rotations int) bool {
    var upperLeft = string(lines[top][left+rotations])
    var upperRight = string(lines[top+rotations][right])
    var bottomLeft = string(lines[bottom-rotations][left])
    var bottomRight = string(lines[bottom][right-rotations])

    //fmt.Printf("top=%d bottom=%d left=%d right=%d rotations=%d ul=%s ur=%s bl=%s br=%s\n", top, bottom, left, right, rotations, upperLeft, upperRight, bottomLeft, bottomRight)

    if upperLeft == "." || upperRight == "." || bottomLeft == "." || bottomRight == "." {
	return false
    } else {
	return true
    }
}

func square_located_at(lines []string, top, bottom, left, right int) bool {
    var upperLeft = string(lines[top][left])
    var upperRight = string(lines[top][right])
    var bottomLeft = string(lines[bottom][left])
    var bottomRight = string(lines[bottom][right])

    fmt.Printf("top=%d bottom=%d left=%d right=%d ul=%s ur=%s bl=%s br=%s\n", top, bottom, left, right, upperLeft, upperRight, bottomLeft, bottomRight)

    if upperLeft == "." || upperRight == "." || bottomLeft == "." || bottomRight == "." {
	return false
    } else {
	return true
    }
}

func main() {
	// 1. Open the file
	file, err := os.Open("input")
	if err != nil {
		log.Fatal(err)
	}
	// Ensure the file closes when the function exits
	defer file.Close()

	var lines []string

	// 2. Create a new Scanner
	scanner := bufio.NewScanner(file)

	// 3. Loop through each line
	for scanner.Scan() {
		line := scanner.Text() // Get the line as a string (newline stripped)
		fmt.Println(line)
		lines = append(lines, line)
	}

	// 4. Check for errors encountered during scanning
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	var squaresFound = 0

	var height = len(lines)
	var width = len(lines[0])
	fmt.Printf("width=%d height=%d\n", width, height)

	for sideLength := 1; sideLength < height; sideLength++ {
		for top := 0; top < height - sideLength; top++ {
			for left := 0; left < width - sideLength; left++ {
				for rotations := 0; rotations < sideLength; rotations++ {
					var right = left + sideLength
					var bottom = top + sideLength

					if rotated_square_located_at(lines, top, bottom, left, right, rotations) {
						squaresFound = squaresFound + 1
					}
				}
			}
		}
	}

	fmt.Println(squaresFound)
}
