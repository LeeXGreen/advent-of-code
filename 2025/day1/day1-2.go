package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
)

type Direction int

const (
	Left = iota
	Right
)

func (d Direction) String() string {
	switch d {
	case Left:
		return "left"
	case Right:
		return "right"
	default:
		return "unknown"
	}
}

type RotationResult struct {
	NewPosition   int
	ZeroCrossings int
}

func rotate(startingPosition int, dialSize int, direction Direction, amount int) RotationResult {
	zeroes := 0
	zeroCrossingNextTick := false
	newPosition := startingPosition
	remaining := amount

	for remaining > 0 {
		// if we hit zero last time, we need to record a crossing now, since we moved off of it
		if zeroCrossingNextTick {
			zeroes++
			zeroCrossingNextTick = false
		}

		// move the dial one click
		switch direction {
		case Left:
			newPosition--
		case Right:
			newPosition++
		default:
			errMsg := fmt.Sprintf("don't know how to rotate in direction %s", direction)
			panic(errMsg)
		}

		if newPosition < 0 {
			newPosition += dialSize
		}

		if newPosition > dialSize-1 {
			newPosition -= dialSize
		}

		// if we just moved to zero, we need one more tick to _cross_ it.
		if newPosition == 0 {
			zeroCrossingNextTick = true
		}

		remaining--
	}

	return RotationResult{NewPosition: newPosition, ZeroCrossings: zeroes}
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

	position := 50
	numZeroes := 0

	// 3. Loop through each line
	for scanner.Scan() {
		line := scanner.Text() // Get the line as a string (newline stripped)
		var dir Direction
		if line[0] == 'L' {
			dir = Left
		} else if line[0] == 'R' {
			dir = Right
		} else {
			errMsg := fmt.Sprintf("don't know how to rotate in direction %s", dir)
			panic(errMsg)
		}

		numString := line[1:len(line)]
		numInt, err := strconv.Atoi(numString)
		if err != nil {
			log.Fatal("Conversion error:", err)
		}

		fmt.Printf("about to rotate %v from %d by %d clicks\n", dir, position, numInt)

		result := rotate(position, 100, dir, numInt)
		position = result.NewPosition

		fmt.Printf("new position is %d\n", position)
		if position < 0 || position > 100 {
			panic("position not allowed!")
		}

		fmt.Printf("crossed zero %d times\n", result.ZeroCrossings)
		var atEnd int
		if position == 0 {
			atEnd = 1
		} else {
			atEnd = 0
		}
		newnumZeroes := numZeroes + result.ZeroCrossings + atEnd
		fmt.Printf("%d + %d during rotation + %d at end of rotation = %d\n", numZeroes, result.ZeroCrossings, atEnd, newnumZeroes)
		numZeroes = newnumZeroes

		fmt.Println("")
	}

	// 4. Check for errors encountered during scanning
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("encountered %d zero positions", numZeroes)
}
