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

func rotate(startingPosition int, dialSize int, direction Direction, amount int) int {
	amount = amount % dialSize

	switch direction {
	case Left:
		newPosition := startingPosition - amount
		if newPosition < 0 {
			newPosition += dialSize
		}
		return newPosition
	case Right:
		newPosition := startingPosition + amount
		if newPosition > dialSize - 1 {
			newPosition -= dialSize
		}
		return newPosition
	}

	return startingPosition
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
			errMsg := fmt.Sprintf("don't know how to rotate in direction %s")
			panic(errMsg)
		}

		numString := line[1:len(line)]
		numInt, err := strconv.Atoi(numString)
		if err != nil {
			log.Fatal("Conversion error:", err)
		}

		//fmt.Printf("about to rotate %v from %d by %d clicks\n", dir, position, numInt)
		position = rotate(position, 100, dir, numInt)
		//fmt.Printf("new position is %d\n", position)
		if position == 0 {
			numZeroes++
			//fmt.Println("encountered another zero")
		}
	}

	// 4. Check for errors encountered during scanning
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("encountered %d zero positions", numZeroes)
}
