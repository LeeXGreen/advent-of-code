package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

// roygbvroygbvroygbv

func distance_to_move_to(from, to string) int {
     var template = "roygbvroygbv"

        if (from == to) {
                return 6
        } else {
		fromIdx := strings.Index(template, from)
		toIdx := strings.Index(template, to)

		if (toIdx < fromIdx) {
			toIdx = toIdx + 6
		}

		return toIdx - fromIdx
	}
}

func main() {
        // start on red
        var index = "r"

	// 1. Open the file
	file, err := os.Open("input")
	if err != nil {
		log.Fatal(err)
	}
	// Ensure the file closes when the function exits
	defer file.Close()

	// 2. Create a new Scanner
	scanner := bufio.NewScanner(file)


	// 3. Loop through each line
	for scanner.Scan() {
		program := scanner.Text() // Get the line as a string (newline stripped)
		fmt.Println(program)

		var distance = 0

		for i, r := range program {
			fmt.Printf("Byte index: %d, Rune: %c\n", i, r)
			newDistance := distance_to_move_to(index, string(r))
			distance += newDistance
			fmt.Printf("distance is %d after move of %d\n\n", distance, newDistance)
			index = string(r)
		}

		fmt.Println(distance)
	}


	// 4. Check for errors encountered during scanning
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
}
