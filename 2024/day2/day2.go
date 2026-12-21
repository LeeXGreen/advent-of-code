package main

import (
	"bufio"
	//"cmp"
	"fmt"
	"log"
	"os"
	//"slices"
	//"regexp"
	"strconv"
	//"strings"
)

// Map applies function f to each element of slice s and returns a new slice.
func Map[T any, U any](s []T, f func(T) U) []U {
	result := make([]U, len(s))
	for i, v := range s {
		result[i] = f(v)
	}
	return result
}

func parseLine(line string) []int {
	var currentNum []rune
	rv := make([]int, 0)

	for _, char := range line {
		if char == ' ' {
			currentInt, err := strconv.Atoi(string(currentNum))
			if err != nil {
				fmt.Println("Conversion error:", err)
			}

			rv = append(rv, currentInt)
			currentNum = make([]rune, 0)

		} else {
			currentNum = append(currentNum, char)
		}
	}

	if len(currentNum) > 0 {
		currentInt, err := strconv.Atoi(string(currentNum))
		if err != nil {
			fmt.Println("Conversion error:", err)
		}

		rv = append(rv, currentInt)
	}

	return rv
}

func absInt(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func isSafe(ints []int) bool {
	var prevNum int
	var increasingIsSet bool
	var isIncreasing bool

	for i, num := range ints {
		if i != 0 {
			diff := num - prevNum
			if !increasingIsSet {
				if diff > 0 {
					isIncreasing = true
				} else {
					isIncreasing = false
				}
				increasingIsSet = true
			}

			if isIncreasing && diff < 0 {
				return false
			} else if !isIncreasing && diff > 0 {
				return false
			} else {
				absDiff := absInt(diff)

				if absDiff == 0 {
					return false
				} else if absDiff > 3 {
					return false
				}
			}
		}

		prevNum = num
	}

	return true
}

func main() {
	// 1. Open the file
	fn := os.Args[1]
	file, err := os.Open(fn)
	if err != nil {
		log.Fatal(err)
	}
	// Ensure the file closes when the function exits
	defer file.Close()

	// 2. Create a new Scanner
	scanner := bufio.NewScanner(file)

	lines := make([]string, 0)

	// 3. Loop through each line
	for scanner.Scan() {
		line := scanner.Text() // Get the line as a string (newline stripped)

		//fmt.Println(line)
		lines = append(lines, line)
	}
	// 4. Check for errors encountered during scanning
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	intLines := Map(lines, parseLine)
	safe := 0
	safeWithMod := 0

IntLine:
	for _, iLine := range intLines {
		if isSafe(iLine) {
			safe++
			safeWithMod++
			continue IntLine
		}

		for i := 0; i < len(iLine); i++ {
			without_i := make([]int, 0)
		J:
			for j := 0; j < len(iLine); j++ {
				if i == j {
					continue J
				}

				without_i = append(without_i, iLine[j])
			}
			if isSafe(without_i) {
				safeWithMod++
				continue IntLine
			}
		}
	}

	fmt.Println("Part One Answer:", safe)
	fmt.Println("Part Two Answer:", safeWithMod)
}
