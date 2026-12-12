package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	//"strconv"
	//"strings"
)

func find_characters(line string, c rune) []int {
	rv := make([]int, 0)

	for i, r := range line {
		if r == c {
			rv = append(rv, i)
		}
	}

	return rv
}

func split_tachyons(tachyonLocations map[int]bool, indexesOfSplitters []int) int {
	toAdd := make([]int, 0)
	toRemove := make([]int, 0)

	numSplits := 0

	for _, s := range indexesOfSplitters {
		if tachyonLocations[s] {
			left := s-1
			right := s+1

			numSplits++

			toAdd = append(toAdd, left)
			toAdd = append(toAdd, right)

			toRemove = append(toRemove, s)
		}
	}

	for _, rem := range toRemove {
		tachyonLocations[rem] = false
	}

	for _, add := range toAdd {
		tachyonLocations[add] = true
	}

	return numSplits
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

	for scanner.Scan() {
		line := scanner.Text() // Get the line as a string (newline stripped)
		lines = append(lines, line)
	}

	// 4. Check for errors encountered during scanning
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	tachyonLocations := make(map[int]bool)
	firstLine := true
	numSplits := 0

	for _, line := range lines {
		if firstLine {
			indexesOfStarts := find_characters(line, 'S')
			if len(indexesOfStarts) < 1 {
				errMsg := fmt.Sprintf("didn't find an S in %s", line)
				panic(errMsg)
			}
			tachyonLocations[indexesOfStarts[0]] = true

			fmt.Println("tachyons located at:", tachyonLocations)

			firstLine = false
		} else {
			indexesOfSplitters := find_characters(line, '^')
			if len(indexesOfSplitters) < 1 {
				// no splitters, skip to the next line
				fmt.Println("continuing through this line")
			} else {
				thisSplits := split_tachyons(tachyonLocations, indexesOfSplitters)
				numSplits += thisSplits
				fmt.Println("after split, tachyons located at:", tachyonLocations)
			}

		}
	}

	fmt.Println("we split", numSplits, "times")
}
