package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	//"slices"
	"strconv"
	"strings"
)

type Problem struct {
	Numbers   []int
	Operation string
}

func (p Problem) Result() int {
	switch p.Operation {
	case "*":
		return Reduce(p.Numbers, 1, func(acc int, num int) int {
			return acc * num
		})
	case "+":
		return Reduce(p.Numbers, 0, func(acc int, num int) int {
			return acc + num
		})
	}

	panic("unreachable")
}

// Map transforms a slice of type T into a slice of type U
func Map[T, U any](slice []T, fn func(T) U) []U {
	result := make([]U, len(slice))
	for i, v := range slice {
		result[i] = fn(v)
	}
	return result
}

// Reduce combines a slice of type T into a single value of type U
func Reduce[T, U any](slice []T, init U, fn func(U, T) U) U {
	acc := init
	for _, v := range slice {
		acc = fn(acc, v)
	}
	return acc
}

func is_vertical_line_of_spaces(lines []string, x int) bool {
	//printGraph(lines)
	//fmt.Println("attempting to find a line at x=", x)

	var line string
	var r rune

	for y := 0; y < len(lines); y++ {
		line = lines[y]
		//fmt.Println("attempting to index into", line)
		r = rune(line[x])

		if r != ' ' {
			//fmt.Println("no line at", x)
			return false
		}
	}

	//fmt.Println("line at", x)
	return true
}

func write_problem(outputRegions [][]string, lines []string, leftSide int, rightSide int) [][]string {
	regionIndex := len(outputRegions)
	outputRegions = append(outputRegions, make([]string, len(lines), len(lines)))

	for y := 0; y < len(lines); y++ {
		runes := make([]rune, 0, rightSide+1-leftSide)
		for x := leftSide; x < rightSide+1; x++ {
			runes = append(runes, rune(lines[y][x]))
		}
		outputRegions[regionIndex][y] = string(runes)
	}

	return outputRegions
}

func split_into_vertical_regions(lines []string) [][]string {
	outputProblems := make([][]string, 0)
	leftSide := 0

	length := len(lines[0])
	for y := 0; y < len(lines); y++ {
		if len(lines[y]) > length {
			length = len(lines[y])
		}
	}

	for x := 0; x < length; x++ {
		// walk across, looking for vertical lines
		if is_vertical_line_of_spaces(lines, x) {
			// when we hit one, write out the whole region we just moved across,
			// counting the line we just found
			outputProblems = write_problem(outputProblems, lines, leftSide, x)

			// set the new left side to one to the right of these spaces
			leftSide = x + 1
		}
	}

	// we won't find a row of spaces at the end, so write out the last problem
	outputProblems = write_problem(outputProblems, lines, leftSide, length-1)

	return outputProblems
}

func read_column(problem []string, x int) string {
	// skip the bottom line
	var sb strings.Builder
	for y := 0; y < len(problem)-1; y++ {
		sb.WriteRune(rune(problem[y][x]))
	}

	return sb.String()
}

func parse_problems_part2(problems [][]string) []Problem {
	outputProblems := make([]Problem, 0, len(problems))

	for _, problem := range problems {
		x := len(problem[0]) - 1

		ints := make([]int, 0, x)

		for x >= 0 {
			numStr := read_column(problem, x)
			trimmed := strings.TrimSpace(numStr)
			if trimmed != "" {
				num, err := strconv.Atoi(trimmed)
				if err != nil {
					fmt.Println("conversion error:", err)
				} else {
					ints = append(ints, num)
				}
			}
			x--
		}
		operation := string(problem[len(problem)-1][0])

		outputProblem := Problem{Numbers: ints, Operation: operation}
		outputProblems = append(outputProblems, outputProblem)
	}

	return outputProblems
}

func parse_problems_part1(problems [][]string) []Problem {
	outputProblems := make([]Problem, 0, len(problems))

	for _, problem := range problems {
		ints := make([]int, 0, len(problem))
		operation := ""

		for i, line := range problem {
			trimmed := strings.TrimSpace(line)

			if i == len(problem)-1 {
				operation = trimmed
			} else {
				num, err := strconv.Atoi(trimmed)
				if err != nil {
					errMsg := fmt.Sprintf("Conversion error %v", err)
					panic(errMsg)
				}
				ints = append(ints, num)
			}
		}

		outputProblem := Problem{Numbers: ints, Operation: operation}
		outputProblems = append(outputProblems, outputProblem)
	}

	return outputProblems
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

	for scanner.Scan() {
		line := scanner.Text() // Get the line as a string (newline stripped)
		lines = append(lines, line)
	}

	// 4. Check for errors encountered during scanning
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	problems := split_into_vertical_regions(lines)
	parsedProblems := parse_problems_part1(problems)
	sums := Map(parsedProblems, func(p Problem) int {
		return p.Result()
	})

	sum := Reduce(sums, 0, func(acc int, val int) int {
		return acc + val
	})

	fmt.Println("grand total for part 1 is", sum)

	parsedProblems2 := parse_problems_part2(problems)
	fmt.Printf("%+v", parsedProblems2)
	sums2 := Map(parsedProblems2, func(p Problem) int {
		return p.Result()
	})

	sum2 := Reduce(sums2, 0, func(acc int, val int) int {
		return acc + val
	})

	fmt.Println("grand total for part 2 is", sum2)
}
