package main

import (
	"bufio"
	//"cmp"
	"fmt"
	"log"
	"os"
	//"slices"
	//"regexp"
	"strconv"
	//"strings"
)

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

type Pair struct {
	x int
	y int
}

func find_trailheads(lines []string) []Pair {
	rv := make([]Pair, 0)

	for y := 0; y < len(lines); y++ {
		line := lines[y]
		for x := 0; x < len(line); x++ {
			thisChar := rune(line[x])
			if thisChar == '0' {
				rv = append(rv, Pair{x: x, y: y})
			}
		}
	}

	return rv
}

func neighbors(location Pair, lines []string) []Pair {
	rv := make([]Pair, 0, 4)

	if location.x > 0 {
		rv = append(rv, Pair{x: location.x - 1, y: location.y})
	}

	if location.x < len(lines[0])-1 {
		rv = append(rv, Pair{x: location.x + 1, y: location.y})
	}

	if location.y > 0 {
		rv = append(rv, Pair{x: location.x, y: location.y - 1})
	}

	if location.y < len(lines)-1 {
		rv = append(rv, Pair{x: location.x, y: location.y + 1})
	}

	return rv
}

func score_for(trailhead Pair, lines []string) int {
	fmt.Println("calculating score_for", trailhead)
	// perform BFS following "hiking trails" and see how many 9s we can reach from this trailhead
	ninesReached := make(map[Pair]bool, 0)

	visited := make(map[Pair]bool, 0)
	visited[trailhead] = true

	queue := make([]Pair, 0, 1)
	queue = append(queue, trailhead)

	head := 0

	for head < len(queue) {
		current := queue[head]
		fmt.Println("in BFS, evaluating", current)
		head++

		currentVal := lines[current.y][current.x]
		var currentValInt int
		var err error
		if currentVal != '.' {
			currentValInt, err = strconv.Atoi(string(currentVal))
			if err != nil {
				fmt.Println("conversion error:", err)
			}
		}

		if currentValInt == 9 {
			ninesReached[current] = true
		}

		allNeighbors := neighbors(current, lines)
		validNeighbors := make([]Pair, 0, 4)
		for _, nei := range allNeighbors {
			val := lines[nei.y][nei.x]
			var valInt int
			var err error
			if val != '.' {
				valInt, err = strconv.Atoi(string(val))
				if err != nil {
					fmt.Println("Conversion error:", err)
				}
			}

			if valInt == (currentValInt + 1) {
				validNeighbors = append(validNeighbors, nei)
			}
		}

		for _, valid := range validNeighbors {
			_, ok := visited[valid]
			if !ok {
				queue = append(queue, valid)
				visited[valid] = true
			}
		}
	}

	fmt.Println("nines reached:", ninesReached)

	score := 0
	for _, _ = range ninesReached {
		score++
	}

	return score
}

func main() {
	// 1. Open the file
	fn := os.Args[1]
	lines := read_lines_from_file(fn)

	trailheads := find_trailheads(lines)
	fmt.Println("%+v", trailheads)

	scoreSum := 0
	for _, th := range trailheads {
		score := score_for(th, lines)
		scoreSum += score
	}

	fmt.Println("score sum is", scoreSum)
}
