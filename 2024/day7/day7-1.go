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

type Equation struct {
	result int
	operands []int
}

func can_solve(eqn Equation) bool {
	if len(eqn.operands) < 2 {
		return false
	}

	//fmt.Println("attempting to solve:", eqn)

	// evaluate it
	// for each possibility of operators:
	// e.g. 21037: 9 7 18 13
	numOperators := len(eqn.operands) - 1 // e.g. 3
	maxCombination := 1 << numOperators // e.g. 8

	for i := 0; i < maxCombination; i++ {
		// each bit represents an operator, 0 is add, 1 is multiply
		//fmt.Println("attempting combination", i, "of", maxCombination)

		running := eqn.operands[0]
		// in the example, our numbers are < 8, so each has 3 usable bits
		for j := 0; j < numOperators; j++ {
			shouldMultiply := i & (1 << j)
			if shouldMultiply == 0 {
				running += eqn.operands[j+1]
			} else {
				running *= eqn.operands[j+1]
			}
		}

		if running == eqn.result {
			//fmt.Println("can solve", eqn)
			return true
		}
	}

	return false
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

		lines = append(lines, line)
	}
	// 4. Check for errors encountered during scanning
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	eqns := make([]Equation, 0, len(lines))
	for _, line := range lines {
		parsingResult := true
		result := make([]rune, 0)

		eqn := Equation{}

		for _, c := range line {
			if parsingResult {
				if c == ':' {
					resultInt, err := strconv.Atoi(string(result))
					if err != nil {
						fmt.Println("Conversion error", err)
					}
					eqn.result = resultInt
					result = make([]rune, 0)
					parsingResult = false
				} else {
					result = append(result, c)	
				}
			} else {
				if c == ' ' {
					if len(result) > 0 {
						theInt, err := strconv.Atoi(string(result))
						if err != nil {
							fmt.Println("Conversion error", err)
						}
						result = make([]rune, 0)
						eqn.operands = append(eqn.operands, theInt)
					}
				} else {
					result = append(result, c)	
				}
			}
		}

		if len(result) > 0 {
			theInt, err := strconv.Atoi(string(result))
			if err != nil {
				fmt.Println("Conversion error", err)
			}
			eqn.operands = append(eqn.operands, theInt)
		}

		eqns = append(eqns, eqn)
	}

	fmt.Println("%+v", eqns)

	sum := 0

	for _, eqn := range eqns {
		if can_solve(eqn) {
			sum += eqn.result
		}
	}

	fmt.Println("Part 1 Answer:", sum)
}
