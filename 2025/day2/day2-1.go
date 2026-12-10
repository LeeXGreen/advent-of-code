package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

type Range struct {
	First  int
	Second int
}

type InvalidID struct {
	Int    int
	String string
}

func is_invalid_ID(id string) bool {
	runes := []rune(id)
	if len(runes)%2 == 1 {
		return false
	}

	firstPtr := 0
	secondPtr := len(runes) / 2

	for secondPtr < len(runes) {
		if runes[firstPtr] != runes[secondPtr] {
			return false
		}

		firstPtr++
		secondPtr++
	}

	return true
}

func main() {
	// 1. Open the file
	file, err := os.Open("input")
	if err != nil {
		log.Fatal(err)
	}
	// Ensure the file closes when the function exits
	defer file.Close()

	invalidIDs := make([]InvalidID, 0)
	problemRanges := make([]Range, 0)

	// 2. Create a new Scanner
	scanner := bufio.NewScanner(file)

	// 3. Loop through each line
	for scanner.Scan() {
		line := scanner.Text() // Get the line as a string (newline stripped)
		ranges := strings.Split(line, ",")
		for _, r := range ranges {
			nums := strings.Split(r, "-")
			first, err := strconv.Atoi(nums[0])
			if err != nil {
				log.Fatal("couldn't convert", err)
			}
			second, err := strconv.Atoi(nums[1])
			if err != nil {
				log.Fatal("couldn't convert", err)
			}
			r := Range{first, second}
			problemRanges = append(problemRanges, r)
		}
	}

	// 4. Check for errors encountered during scanning
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	fmt.Println("%+v", problemRanges)

	for _, pr := range problemRanges {
		fmt.Println("about to check:", pr)

		for i := pr.First; i <= pr.Second; i++ {
			str := strconv.Itoa(i)
			invalid := is_invalid_ID(str)
			fmt.Println("checking", str, "invalid=", invalid)
			if invalid {
				invalidIDs = append(invalidIDs, InvalidID{Int: i, String: str})
			}
		}
	}

	fmt.Printf("found %d invalid IDs: %v", len(invalidIDs), invalidIDs)

	sum := 0
	for _, invalidID := range invalidIDs {
		sum += invalidID.Int
	}

	fmt.Printf("sum is %d", sum)
}
