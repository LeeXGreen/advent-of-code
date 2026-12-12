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

func split_tachyons(tachyonLocations map[int]int, indexesOfSplitters []int) int {
	toAdd := make(map[int]int)
	toRemove := make([]int, 0)

	numSplits := 0

	for _, s := range indexesOfSplitters {
		if tachyonLocations[s] > 0 {
			left := s-1
			right := s+1

			numSplits++

			toAdd[left] += tachyonLocations[s]
			toAdd[right] += tachyonLocations[s]

			toRemove = append(toRemove, s)
		}
	}

	for _, rem := range toRemove {
		tachyonLocations[rem] = 0
	}

	for add, amount := range toAdd {
		tachyonLocations[add] += amount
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

	tachyonLocations := make(map[int]int)
	firstLine := true
	numSplits := 0

	for _, line := range lines {
		if firstLine {
			indexesOfStarts := find_characters(line, 'S')
			if len(indexesOfStarts) < 1 {
				errMsg := fmt.Sprintf("didn't find an S in %s", line)
				panic(errMsg)
			}
			tachyonLocations[indexesOfStarts[0]] = 1

			fmt.Println("tachyons located at:", tachyonLocations)

			firstLine = false
		} else {
			indexesOfSplitters := find_characters(line, '^')
			if len(indexesOfSplitters) < 1 {
				// no splitters, skip to the next line
				//fmt.Println("continuing through this line")
			} else {
				fmt.Println("found splitters at:", indexesOfSplitters)
				thisSplits := split_tachyons(tachyonLocations, indexesOfSplitters)
				numSplits += thisSplits
				fmt.Println("after split, tachyons located at:", tachyonLocations)
			}
		}
	}

	fmt.Println("we split", numSplits, "times")

	numTimelines := 0
	for _, timelines := range tachyonLocations {
		numTimelines += timelines
	}

	fmt.Println("we had", numTimelines, "timelines")
}