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
	"strings"
)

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
	enabled := true

	for i := 0; i < len(line) - 8; i++ {
		// attempt to parse a mul instruction starting at i.
		//fmt.Println("attempting to parse instruction starting at", i)
		j := i

		potentialMul := string(line[j:j+4])
		//fmt.Println("potential Mul", potentialMul)
		if potentialMul == "mul(" {
			j = j + 4
			firstNum, numDigitsParsed := parseDigits(line, j)
			j = j + numDigitsParsed
			if rune(line[j]) == ',' {
				j++
				secondNum, numDigitsParsed := parseDigits(line, j)
				j = j + numDigitsParsed
				if rune(line[j]) == ')' {
					if enabled {
						fmt.Println("about to multiply", firstNum, secondNum)
						product := firstNum * secondNum
						runningSum += product
					} else {
						fmt.Println("parsed as multiply but disabled: ", firstNum, secondNum)
					}
				}
			}
		} else {
			potentialDo := string(line[j:j+2])
			//fmt.Println("potential do", potentialDo)
			if potentialDo == "do" {
				j = j + 2
				theseChars := string(line[j:j+2])
				longerChars := string(line[j:j+5])

				//fmt.Println("matched do, checking", theseChars, longerChars)

				if theseChars == "()" {
					fmt.Println("enabling")
					enabled = true
				} else if longerChars == "n't()" {
					fmt.Println("disabling")
					enabled = false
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

	// The do()/don't() state is part of the instruction stream and persists
	// across lines, so parse the whole input as one stream.
	stream := strings.Join(lines, "\n")
	total := parse_mul_total(stream)

	fmt.Println("Answer:", total)
}
