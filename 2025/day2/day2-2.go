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

func values_at(runes []rune, pointers []int) []rune {
	rv := make([]rune, 0, len(pointers))

	for _, ptr := range pointers {
		val := runes[ptr]
		rv = append(rv, val)
	}

	return rv
}

func allEqual[T comparable](s []T) bool {
	for i := 1; i < len(s); i++ {
		if s[i] != s[0] {
			return false
		}
	}
	return true
}

func is_invalid_ID_part_two(id string) bool {
	runes := []rune(id)
	length := len(runes)

	//fmt.Println("evaluating ", id)
PatternLength:
	for patternLength := 1; patternLength < len(runes); patternLength++ {
		//fmt.Println("pattern length ", patternLength)

		if (length % patternLength) != 0 {
			//fmt.Println("skipping pattern of length", patternLength, "for string length", length)
			continue PatternLength
		}

		pointers := make([]int, 0)
		for i := 0; i < len(runes); i += patternLength {
			pointers = append(pointers, i)
		}

		for pointers[len(pointers)-1] < len(runes) {
			values := values_at(runes, pointers)

			if !allEqual(values) {
				continue PatternLength
			}

			for i, ptr := range pointers {
				pointers[i] = ptr + 1
			}
		}

		fmt.Println("found", id, "invalid with pattern ", string(runes[0:patternLength]))

		return true
	}

	//errMsg := fmt.Sprintf("ended up in a weird spot for %s", id)
	//panic(errMsg)

	return false
}

func is_invalid_ID(id string) bool {
	runes := []rune(id)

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
			invalid := is_invalid_ID_part_two(str)
			if invalid {
				fmt.Println("checking", str, "invalid=", invalid)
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
