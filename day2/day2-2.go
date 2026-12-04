package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

// roygbvroygbvroygbv

func rearrange_program_for_max_distance(countsLeft map[string]int) string {
	var index = "r"

	var total = 0
	for _, value := range countsLeft {
		total += value
	}

	var sb strings.Builder

	for total > 0 {
		var maxDistanceThisIteration = 0
		var keyForMaxDistance = ""

		for key, value := range countsLeft {
			if value < 1 {
				continue
			} else {
				var distanceThisKey = distance_to_move_to(index, key)
				if distanceThisKey > maxDistanceThisIteration {
					maxDistanceThisIteration = distanceThisKey
					keyForMaxDistance = key
				}
			}
		}

		countsLeft[keyForMaxDistance] = countsLeft[keyForMaxDistance] - 1
		total = total - 1
		sb.WriteString(keyForMaxDistance)
	}

	newProgram := sb.String()
	return newProgram
}

func distance_to_move_to(from, to string) int {
	var template = "roygbvroygbv"

	if from == to {
		return 6
	} else {
		fromIdx := strings.Index(template, from)
		toIdx := strings.Index(template, to)

		if toIdx < fromIdx {
			toIdx = toIdx + 6
		}

		return toIdx - fromIdx
	}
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

	var countsLeft = map[string]int{}
	var total = 0

	// 3. Loop through each line
	for scanner.Scan() {
		program := scanner.Text() // Get the line as a string (newline stripped)
		fmt.Println(program)

		for i, r := range program {
			fmt.Printf("Byte index: %d, Rune: %c\n", i, r)
			countsLeft[string(r)] = countsLeft[string(r)] + 1
			total = total + 1
		}

		fmt.Println(countsLeft)
	}

	var index = "r"
	var newProgram = rearrange_program_for_max_distance(countsLeft)
	var distance = 0

	for i, r := range newProgram {
		fmt.Printf("Byte index: %d, Rune: %c\n", i, r)
		newDistance := distance_to_move_to(index, string(r))
		distance += newDistance
		fmt.Printf("distance is %d after move of %d\n\n", distance, newDistance)
		index = string(r)
	}

	fmt.Println(distance)

	// 4. Check for errors encountered during scanning
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
}
