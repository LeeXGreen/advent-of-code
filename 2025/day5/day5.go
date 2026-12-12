package main

import (
	"bufio"
	"cmp"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
)

type Range struct {
	Min int
	Max int
}

func (r Range) includes(val int) bool {
	return r.Min <= val && r.Max >= val
}

func load_ranges(rangeLines []string) []Range {
	ranges := make([]Range, 0)

	for _, line := range rangeLines {
		parts := strings.Split(line, "-")

		minStr := parts[0]
		maxStr := parts[1]

		min, err := strconv.Atoi(minStr)
		if err != nil {
			errMsg := fmt.Sprintf("conversion error: %v", err)
			panic(errMsg)
		}
		max, err := strconv.Atoi(maxStr)
		if err != nil {
			errMsg := fmt.Sprintf("conversion error: %v", err)
			panic(errMsg)
		}

		ranges = append(ranges, Range{Min: min, Max: max})
	}

	return ranges
}

// Map transforms a slice of type T into a slice of type U
func Map[T any, U any](slice []T, fn func(T) U) []U {
	result := make([]U, len(slice))
	for i, v := range slice {
		result[i] = fn(v)
	}
	return result
}

func compact_ranges(ranges []Range) []Range {
	slices.SortFunc(ranges, func(a, b Range) int {
		return cmp.Compare(a.Min, b.Min)
	})

	outputRanges := make([]Range, 0)
	current := ranges[0]

	for i := 1; i < len(ranges); i++ {
		next := ranges[i]

		if next.Min <= current.Max {
			current.Max = max(current.Max, next.Max)
		} else {
			outputRanges = append(outputRanges, current)
			current = next
		}
	}
	outputRanges = append(outputRanges, current)

	return outputRanges
}

func load_ingredients(ingredientLines []string) []int {
	rv := make([]int, 0, len(ingredientLines))

	for _, line := range ingredientLines {
		num, err := strconv.Atoi(line)
		if err != nil {
			errMsg := fmt.Sprintf("conversion error: %v", err)
			panic(errMsg)
		}

		rv = append(rv, num)
	}

	return rv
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

	rangeLines := make([]string, 0)
	ingredientLines := make([]string, 0)
	inIngredients := false

	// 3. Loop through each line
	for scanner.Scan() {
		line := scanner.Text() // Get the line as a string (newline stripped)
		if line == "" {
			inIngredients = true
			continue
		}

		if inIngredients {
			ingredientLines = append(ingredientLines, line)
		} else {
			rangeLines = append(rangeLines, line)
		}
	}

	// 4. Check for errors encountered during scanning
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	ranges := load_ranges(rangeLines)
	fmt.Printf("ranges: %+v", ranges)

	ranges = compact_ranges(ranges)
	fmt.Printf("ranges after compaction: %+v", ranges)

	ingredients := load_ingredients(ingredientLines)
	fmt.Printf("ingredients: %+v", ingredients)

	numFresh := 0

Ingredient:
	for _, i := range ingredients {
		for _, r := range ranges {
			if r.includes(i) {
				fmt.Println(i, "is fresh")
				numFresh++
				continue Ingredient
			}
		}
	}

	fmt.Printf("have %d fresh ingredients from the list\n", numFresh)

	allNumFresh := 0

	for _, r := range ranges {
		numIncluded := r.Max + 1 - r.Min
		allNumFresh += numIncluded
	}

	fmt.Printf("have %d total fresh ingredients\n", allNumFresh)
}
