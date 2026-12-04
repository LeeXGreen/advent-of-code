package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func fold_to_length(pattern string, length int) [][]string {
	var columns = make([][]string, 0, length)
	var i int
	for i = 0; i < length; i++ {
		columns = append(columns, make([]string, 0, len(pattern) / length))
	}

	i = 0
	for _, r := range pattern {
		columns[i] = append(columns[i], string(r))
		i = (i + 1) % length
	}

	return columns
}

func minimum_chars_to_reprint(pattern string) int {
	PatternLength:
        for newPatternLength := 1; newPatternLength < len(pattern); newPatternLength++ {
		var columns = fold_to_length(pattern, newPatternLength)
		fmt.Printf("pattern=%s length=%d %+v\n", pattern, newPatternLength, columns)
		for _, r := range columns {
			var value = ""
			// for each column: if it's all ? or just one non-? value, that's a pass
			for _, s := range r {
				if s == "?" {
					continue
				} else if value == "" {
					value = s
				} else if value == s {
					continue
				} else {
					// this is failure -- we already encountered one non-? character and got another
					continue PatternLength			
				}
			}
		}
		// if we got to here, this pattern length is a success, so return the shortest one
		return newPatternLength
	}

	return len(pattern)
}

func main() {
	// 1. Open the file
	file, err := os.Open("input")
	if err != nil {
		log.Fatal(err)
	}
	// Ensure the file closes when the function exits
	defer file.Close()

	var lines []string

	// 2. Create a new Scanner
	scanner := bufio.NewScanner(file)

	// 3. Loop through each line
	for scanner.Scan() {
		line := scanner.Text() // Get the line as a string (newline stripped)
		fmt.Println(line)
		lines = append(lines, line)
	}

	// 4. Check for errors encountered during scanning
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	var totalChars = 0

	for i := 0; i < len(lines); i++ {
		var minimumChars = minimum_chars_to_reprint(lines[i])
		totalChars += minimumChars
	}

	fmt.Println(totalChars)
}
