package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"regexp"
	"strconv"
	"strings"
)

type PositionTypeEnum int

const (
	PositionUnknown PositionTypeEnum = iota
	PositionAbsolute
	PositionRelative
	PositionBetween
)

type Position struct {
	Name string
	Type PositionTypeEnum

	LocationOne string
	LocationTwo string

	X int
	Y int
}

type Pair struct {
	X int
	Y int
}

func find_location(name string, positions map[string]Position, locations map[string]Pair) Pair {
	resolvedPair, ok := locations[name]
	if ok {
		return resolvedPair
	}

	p := positions[name]
	var pair Pair
	switch p.Type {
	case PositionAbsolute:
		pair = Pair{X: p.X, Y: p.Y}
	case PositionRelative:
		resolvedLocation := find_location(p.LocationOne, positions, locations)
		newX := resolvedLocation.X + p.X
		newY := resolvedLocation.Y + p.Y

		pair = Pair{X: newX, Y: newY}
	case PositionBetween:
		resolvedLocationOne := find_location(p.LocationOne, positions, locations)
		resolvedLocationTwo := find_location(p.LocationTwo, positions, locations)

		newX := (resolvedLocationOne.X + resolvedLocationTwo.X) / 2
		newY := (resolvedLocationOne.Y + resolvedLocationTwo.Y) / 2

		pair = Pair{X: newX, Y: newY}
	default:
		errMsg := fmt.Sprintf("behavior not encoded for type=%d obj=%v", p.Type, p)
		panic(errMsg)
	}

	locations[name] = pair
	return pair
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

	positions := make(map[string]Position)
	locations := make(map[string]Pair)

	absolute := regexp.MustCompile(`([A-Z]+) is at (\d+),(\d+)`)
	relative := regexp.MustCompile(`([A-Z]+) is ([-+]\d+),([-+]\d+) from ([A-Z]+)`)
	between := regexp.MustCompile(`([A-Z]+) is between ([A-Z]+) and ([A-Z]+)`)

	// 3. Loop through each line
	for scanner.Scan() {
		line := scanner.Text() // Get the line as a string (newline stripped)
		if strings.Contains(line, "at") {
			submatches := absolute.FindStringSubmatch(line)
			if len(submatches) > 0 {
				name := submatches[1]
				xString := submatches[2]
				yString := submatches[3]

				xInt, err := strconv.Atoi(xString)
				if err != nil {
					fmt.Println("Conversion error for ", xString, "err=", err)
				}
				yInt, err := strconv.Atoi(yString)
				if err != nil {
					fmt.Println("Conversion error for ", yString, "err=", err)
				}

				position := Position{Name: name, Type: PositionAbsolute, X: xInt, Y: yInt}
				positions[name] = position
			}
		} else if strings.Contains(line, "between") {
			submatches := between.FindStringSubmatch(line)
			if len(submatches) > 0 {
				name := submatches[1]
				locationOne := submatches[2]
				locationTwo := submatches[3]

				position := Position{Name: name, Type: PositionBetween, LocationOne: locationOne, LocationTwo: locationTwo}
				positions[name] = position
			}
		} else {
			submatches := relative.FindStringSubmatch(line)
			if len(submatches) > 0 {
				name := submatches[1]
				xString := submatches[2]
				yString := submatches[3]
				locationOne := submatches[4]

				xInt, err := strconv.Atoi(xString)
				if err != nil {
					fmt.Println("Conversion error for ", xString, "err=", err)
				}
				yInt, err := strconv.Atoi(yString)
				if err != nil {
					fmt.Println("Conversion error for ", yString, "err=", err)
				}

				position := Position{Name: name, Type: PositionRelative, LocationOne: locationOne, X: xInt, Y: yInt}
				positions[name] = position
			}
		}
	}

	// 4. Check for errors encountered during scanning
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	fmt.Println("%v", positions)

	// start with SHOVEL and resolve outwards
	shovelPair := find_location("SHOVEL", positions, locations)
	fmt.Println("SHOVEL is at %v", shovelPair)

	//this doesn't work because we need to extrapolate information that isn't explicit :(
	//xPair := find_location("X", positions, locations)
	//fmt.Println("X is at %v", xPair)
}
