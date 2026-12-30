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

func rating_for(trailhead Pair, lines []string) int {
	fmt.Println("calculating rating_for", trailhead)
	// perform DFS following "hiking trails" and see how many different paths to a 9 we can reach from this trailhead
	memo := make(map[Pair]int, 0)

	var dfs func(current Pair) int
	dfs = func(current Pair) int {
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
			return 1
		}

		if val, ok := memo[current]; ok {
			return val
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

		total := 0
		for _, valid := range validNeighbors {
			total += dfs(valid)
		}
		return total
	}

	return dfs(trailhead)
}

func main() {
	// 1. Open the file
	fn := os.Args[1]
	lines := read_lines_from_file(fn)

	trailheads := find_trailheads(lines)
	fmt.Println("%+v", trailheads)

	scoreSum := 0
	for _, th := range trailheads {
		score := rating_for(th, lines)
		scoreSum += score
	}

	fmt.Println("score sum is", scoreSum)
}
