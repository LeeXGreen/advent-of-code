package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
)

func maxOutput(line string) int {
	runes := []rune(line)

	maxSeen := 0

	for i := 0; i < len(runes) - 1; i++ {
		for j := i + 1; j < len(runes); j++ {
			firstVal, secondVal := runes[i], runes[j]
			str := string([]rune{firstVal, secondVal})
			i, err := strconv.Atoi(str)
			if err != nil {
				log.Fatal(err)
			}

			if i > maxSeen {
				maxSeen = i
			}
		}
	}

	return maxSeen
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
	totalOutput := 0

	// 3. Loop through each line
	for scanner.Scan() {
		line := scanner.Text() // Get the line as a string (newline stripped)
		lines = append(lines, line)
	}

	// 4. Check for errors encountered during scanning
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	for _, line := range lines {
		thisOutput := maxOutput(line)
		fmt.Println("evaluated", line, "and got", thisOutput)
		totalOutput += thisOutput
	}

	fmt.Println("got", totalOutput, "total output")
}
