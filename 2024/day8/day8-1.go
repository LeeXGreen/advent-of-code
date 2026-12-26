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

type Pair struct {
	x int
	y int
}

func read_lines_from_file(filename string) []string {
	file, err := os.Open(filename)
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

	return lines
}

func find_antennas(lines []string) map[rune][]Pair {
	rv := make(map[rune][]Pair, 0)

	for y := 0; y < len(lines); y++ {
		thisLine := lines[y]
		for x := 0; x < len(thisLine); x++ {
			thisChar := rune(thisLine[x])
			if thisChar != '.' {
				pairList, ok := rv[thisChar]
				if !ok {
					pairList = make([]Pair, 0, 1)
				}
				rv[thisChar] = append(pairList, Pair{x:x, y:y})
			}
		}
	}

	return rv
}

func antinode_locations(first, second Pair) []Pair {
	xDiff := first.x - second.x
	yDiff := first.y - second.y

	firstAntiNode := Pair{first.x+xDiff, first.y+yDiff}
	secondAntiNode := Pair{second.x-xDiff, second.y-yDiff}

	return []Pair{firstAntiNode, secondAntiNode}
}

func main() {
	// 1. Open the file
	fn := os.Args[1]
	lines := read_lines_from_file(fn)

	locationsByFrequency := find_antennas(lines)
	//fmt.Println("%+v", locationsByFrequency)

	antiNodeMap := make(map[Pair]bool, 0)

	for _, pairList := range locationsByFrequency {
		for i := 0; i < len(pairList); i++ {
			first := pairList[i]
			for j := i + 1; j < len(pairList); j++ {
				second := pairList[j]
				antiNodeLocations := antinode_locations(first, second)

				for _, anl := range antiNodeLocations {
					if 0 <= anl.x && anl.x < len(lines[0]) && 0 <= anl.y && anl.y < len(lines) {
						antiNodeMap[anl] = true
					}
				}
			}
		}
	}

	// how many entries in antiNodeMap?
	sum := 0
	for _, _ = range antiNodeMap {
		sum++
	}

	fmt.Println("Answer:", sum)
}
