package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func get_neighboring_paper_rolls(lines []string, x int, y int) int {
	numNeighbors := 0
	//fmt.Println("checking at x=", x, "y=", y)

	hasLeft := x > 0
	hasTop := y > 0

	rightSide := len(lines[y]) - 1
	bottomSide := len(lines) - 1

	hasRight := x < rightSide
	hasBottom := y < bottomSide

	if (hasTop && hasLeft) {
		topLeftNeighbor := lines[y-1][x-1]
		if topLeftNeighbor == '@' || topLeftNeighbor == 'x' {
			//fmt.Println("has top left")
			numNeighbors++
		}
	}

	if (hasTop) {
		topNeighbor := lines[y-1][x]
		if topNeighbor == '@' || topNeighbor == 'x' {
			//fmt.Println("has top")
			numNeighbors++
		}
	}

	if (hasTop && hasRight) {
		topRightNeighbor := lines[y-1][x+1]
		if topRightNeighbor == '@' || topRightNeighbor == 'x' {
			//fmt.Println("has top right")
			numNeighbors++
		}
	}

	if (hasLeft) {
		leftNeighbor := lines[y][x-1]
		if leftNeighbor == '@' || leftNeighbor == 'x' {
			//fmt.Println("has left")
			numNeighbors++
		}
	}

	if (hasRight) {
		rightNeighbor := lines[y][x+1]
		if rightNeighbor == '@' || rightNeighbor == 'x' {
			//fmt.Println("has right")
			numNeighbors++
		}
	}

	if (hasBottom && hasLeft) {
		bottomLeftNeighbor := lines[y+1][x-1]
		if bottomLeftNeighbor == '@' || bottomLeftNeighbor == 'x' {
			//fmt.Println("has bottom left")
			numNeighbors++
		}
	}

	if (hasBottom) {
		bottomNeighbor := lines[y+1][x]
		if bottomNeighbor == '@' || bottomNeighbor == 'x' {
			//fmt.Println("has bottom")
			numNeighbors++
		}
	}

	if (hasBottom && hasRight) {
		bottomRightNeighbor := lines[y+1][x+1]
		if bottomRightNeighbor == '@' || bottomRightNeighbor == 'x' {
			//fmt.Println("has bottom right")
			numNeighbors++
		}
	}

	//fmt.Println("checking at x=", x, "y=", y, " found", numNeighbors)
	return numNeighbors
}

func remove_marked(lines []string) int {
	numRemoved := 0

	for y := 0; y < len(lines); y++ {
		runes := []rune(lines[y])
		for i, c := range runes {
			if c == 'x' {
				runes[i] = '.'
				numRemoved++
			}
		}
		str := string(runes)
		lines[y] = str
	}

	return numRemoved
}

func mark_all_accessible(lines []string) int {
	numAccessible := 0

	for y := 0; y < len(lines); y++ {
		for x := 0; x < len(lines[y]); x++ {
			thisIsARoll := lines[y][x] == '@'
			if !thisIsARoll {
				continue
			}

			numNeighbors := get_neighboring_paper_rolls(lines, x, y)
			if numNeighbors < 4 {
				numAccessible++

				runes := []rune(lines[y])
				runes[x] = 'x'
				lines[y] = string(runes)
			}

		}
	}

	return numAccessible
}
func main() {
	// 1. Open the file
	file, err := os.Open("input")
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

	wantToContinue := true
	numRemoved := 0

	for wantToContinue {
		numThisRun := mark_all_accessible(lines) 
		fmt.Printf("found %d accessible rolls\n", numThisRun)

		wantToContinue = numThisRun > 0

		numRemovedThisRun := remove_marked(lines)
		numRemoved += numRemovedThisRun

		for _, line := range lines {
			fmt.Println(line)
		}
	}
	fmt.Printf("removed %d rolls\n", numRemoved)
}
