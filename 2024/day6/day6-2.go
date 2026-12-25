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

type LocationAndDirection struct {
	x   int
	y   int
	dir Direction
}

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
		thisChar := rune(lines[nextY][nextX])
		if thisChar == '#' || thisChar == 'O' {
			return true
		} else {
			return false
		}
	} else {
		return false
	}
}

// place_obstacle_at puts an 'O' at (x, y) and returns the character it
// replaced, so remove_obstacle_at can restore it exactly.
func place_obstacle_at(x, y int, lines []string) byte {
	b := []byte(lines[y])
	orig := b[x]
	b[x] = 'O'
	lines[y] = string(b)
	return orig
}

func remove_obstacle_at(x, y int, lines []string, orig byte) {
	b := []byte(lines[y])
	b[x] = orig
	lines[y] = string(b)
}

func check_for_loop(x, y int, dir Direction, lines []string) bool {
	locally_visited := make(map[LocationAndDirection]bool, 0)
	for 0 <= x && 0 <= y && x < len(lines[0]) && y < len(lines) {
		lad := LocationAndDirection{x: x, y: y, dir: dir}
		if locally_visited[lad] == true {
			return true
		} else {
			locally_visited[lad] = true
		}

		// once we have an obstacle in front of us, turn right
		if obstacle_in_front_of_us(x, y, dir, lines) {
			dir = turn_right(dir)
		} else {
			// walk forward until there is an obstacle in front of us
			x, y = apply_direction(x, y, dir)
		}
	}

	return false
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
	visited := make(map[Pair]map[Direction]bool, 0)
	checked := make(map[Pair]bool, 0)
	sum := 0
	numPotentialLoops := 0

	for 0 <= guardX && 0 <= guardY && guardX < len(lines[0]) && guardY < len(lines) {
		pair := Pair{x: guardX, y: guardY}
		_, ok := visited[pair]
		if !ok {
			visited[pair] = make(map[Direction]bool, 0)
		}
		visited[pair][dir] = true

		// once we have an obstacle in front of us, turn right
		if obstacle_in_front_of_us(guardX, guardY, dir, lines) {
			dir = turn_right(dir)
		} else {
			// walk forward until there is an obstacle in front of us
			nextX, nextY := apply_direction(guardX, guardY, dir)
			nextPair := Pair{x: nextX, y: nextY}
			// only test each square the first time it is the next square: that
			// is the moment the walk would diverge, so simulating from here is
			// equivalent to simulating from the start. Testing a square again
			// on a later visit would simulate a guard state that the modified
			// walk never actually reaches (and would double-count it).
			if 0 <= nextX && 0 <= nextY && nextX < len(lines[0]) && nextY < len(lines) && !checked[nextPair] {
				checked[nextPair] = true
				orig := place_obstacle_at(nextX, nextY, lines)
				if check_for_loop(guardX, guardY, dir, lines) {
					numPotentialLoops++
				}
				remove_obstacle_at(nextX, nextY, lines, orig)
			}

			guardX = nextX
			guardY = nextY
		}
	}

	for _, _ = range visited {
		sum++
	}

	fmt.Println("Part 1: touched", sum, "unique squares")
	fmt.Println("Part 2: there are", numPotentialLoops, "spots to make a loop")
}
