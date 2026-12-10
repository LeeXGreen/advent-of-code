package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
)

// Map applies function f to each element of slice s and returns a new slice.
func Map[T any, U any](s []T, f func(T) U) []U {
	result := make([]U, len(s))
	for i, v := range s {
		result[i] = f(v)
	}
	return result
}

func maxOutputDigits(digits []int, length int) []int {
	fmt.Println("trying to find maxOutput from", digits, "(length ", len(digits), ") with requested length", length)
	if length == 1 {
		return []int{slices.Max(digits)}
	}

	lastIndex := len(digits) - length + 1
	fmt.Printf("lastIndex is %d so we will be indexing with [%d:%d] which will get us chars from %d to %d inclusive\n", lastIndex, 0, lastIndex, 0, lastIndex-1)

	bestLead := slices.Max(digits[0:lastIndex])
	leadIndex := 0
	for leadIndex < lastIndex {
		if digits[leadIndex] == bestLead {
			break
		}
		leadIndex++
	}
	fmt.Printf("bestLead is %d and leadIndex is %d\n", bestLead, leadIndex)

	rv := make([]int, 0, length)

	rv = append(rv, bestLead)
	rest := maxOutputDigits(digits[leadIndex+1:len(digits)], length-1)
	rv = append(rv, rest...)

	return rv
}

func maxOutput(line string, numBatteries int) int {
	if len(line) < numBatteries {
		errMsg := fmt.Sprintf("cannot turn on %d batteries, there are only %d", numBatteries, len(line))
		panic(errMsg)
	}

	runes := []rune(line)
	digits := Map(runes, func(c rune) int {
		num, err := strconv.Atoi(string(c))
		if err != nil {
			log.Fatal(err)
		}
		return num
	})

	maxOutputInDigits := maxOutputDigits(digits, numBatteries)
	var sb strings.Builder

	for _, digit := range maxOutputInDigits {
		str := strconv.Itoa(digit)
		sb.WriteString(str)
	}

	num, err := strconv.Atoi(sb.String())
	if err != nil {
		log.Fatal(err)
	}

	return num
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
		thisOutput := maxOutput(line, 12)
		fmt.Println("evaluated", line, "and got", thisOutput)
		totalOutput += thisOutput
	}

	fmt.Println("got", totalOutput, "total output")
}
