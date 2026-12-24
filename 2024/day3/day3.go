package main

import (
	"bufio"
	//"cmp"
	"fmt"
	"log"
	"os"
	"slices"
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

func absInt(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func parseDigits(line string, startIndex int) (int, int) {
	var num int
	var numDigitsParsed int
	numbers := []rune{'0', '1', '2', '3', '4', '5', '6', '7', '8', '9'}

	runes := make([]rune, 0)
	for i := startIndex; i < startIndex + 3; i++ {
		if i < len(line) {
			thisChar := rune(line[i])
			if slices.Contains(numbers, thisChar) {
				runes = append(runes, thisChar)
				numDigitsParsed++
			} else if thisChar == ',' {
				break
			}
		}
	}

	num, err := strconv.Atoi(string(runes))
	if err != nil {
		fmt.Println("Conversion error:", err, "trying to convert", string(runes))
	}

	return num, numDigitsParsed
}

func parse_mul_total(line string) int {
	runningSum := 0

	for i := 0; i < len(line) - 8; i++ {
		// attempt to parse a mul instruction starting at i.
		//fmt.Println("attempting to parse instruction starting at", i)

		j := i

		potentialMul := string(line[j:j+4])
		//fmt.Println("potential Mul", potentialMul)
		if potentialMul == "mul(" {
			j = i + 4
			firstNum, numDigitsParsed := parseDigits(line, j)
			j = j + numDigitsParsed
			if rune(line[j]) == ',' {
				j++
				secondNum, numDigitsParsed := parseDigits(line, j)
				j = j + numDigitsParsed
				if rune(line[j]) == ')' {
					fmt.Println("about to multiply", firstNum, secondNum)
					product := firstNum * secondNum
					runningSum += product
				}
			}
		}
	}

	return runningSum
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

	total := 0

	for _, line := range lines {
		subtotal := parse_mul_total(line)
		fmt.Println("sub total is", subtotal)

		total += subtotal
	}

	fmt.Println("Answer:", total)
}
