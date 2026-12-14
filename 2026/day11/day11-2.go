package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"slices"
	"strings"
	"strconv"
)

func parse_condition(condition string) (string, int) {
	conditionParts := strings.Split(condition, " ")
	if len(conditionParts) < 3 {
		return "", 0
	}

	comparator := conditionParts[1]
	comparandStr := conditionParts[2]

	comparandInt, err := strconv.Atoi(comparandStr)
	if err != nil {
		fmt.Println("conversion error:", err)
		return "", 0
	}

	return comparator, comparandInt
}

func reverse_lines(lines []string, desiredEndValue int) []int {
	i := len(lines) - 1

	validNumbers := []int{desiredEndValue}

	for i >= 0 {
		newValidNumbers := make([]int, 0, len(validNumbers))

		line := lines[i]
		fmt.Println("attempting to reverse", line, "starting with", validNumbers)
		if strings.Contains(line, "if") {
			// reversing a conditional line creates a split in the logic where we must follow both paths

			parts := strings.Split(line, " if ")
			if len(parts) > 1 {
				operation := parts[0]
				condition := parts[1]
				fmt.Println("operation is", operation, "condition is", condition)
				comparator, comparandInt := parse_condition(condition)

				operationParts := strings.Split(operation, " = ")

				additionParts := strings.Split(operationParts[1], " + ")
				if len(additionParts) > 1 {
					theInt, err := strconv.Atoi(additionParts[1])
					if err != nil {
						fmt.Println("Conversion error:", err)
					} else {
						fmt.Println("parsed successfuly as:", theInt)
					}
	
					// reverse operation: vn = acc + theInt
					// reverse operation: vn - theInt = acc
					for _, vn := range validNumbers {
						reversedOperationResult := vn - theInt

						// see if reversing the result yields a number that matches the condition
						// if so, we need to split and follow both paths
						if condition_met(reversedOperationResult, comparator, comparandInt) {
							newValidNumbers = append(newValidNumbers, reversedOperationResult)
							newValidNumbers = append(newValidNumbers, vn)
						} else {
							newValidNumbers = append(newValidNumbers, vn)
						}
					}
				}
	
				subtractionParts := strings.Split(operationParts[1], " - ")
				if len(subtractionParts) > 1 {
					theInt, err := strconv.Atoi(subtractionParts[0])
					if err != nil {
						fmt.Println("Conversion error:", err)
					} else {
						fmt.Println("parsed successfully as:", theInt)
					}

					// reverse operation: vn = theInt - acc
					// reverse operation: vn + acc = theInt
					// reverse operation: acc = theInt - vn
					for _, vn := range validNumbers {
						reversedOperationResult := theInt - vn
						if condition_met(reversedOperationResult, comparator, comparandInt) {
							newValidNumbers = append(newValidNumbers, reversedOperationResult)
							newValidNumbers = append(newValidNumbers, vn)
						} else {
							newValidNumbers = append(newValidNumbers, vn)
						}
					}
				}
	
				slices.Sort(newValidNumbers)
				newValidNumbers = slices.Compact(newValidNumbers)
				validNumbers = newValidNumbers
			} else {
				panic("found if but can't split?")
			}
		} else {
			// reversing a non-conditional line just modifies the numbers
			parts := strings.Split(line, " = ")
			operation := parts[1]

			fmt.Println("parsed as non-conditional, want to reverse", operation)
	
			operationParts := strings.Split(operation, " + ")
			if len(operationParts) > 1 {
				theInt, err := strconv.Atoi(operationParts[1])
				if err != nil {
					fmt.Println("Conversion error:", err)
				} else {
					fmt.Println("parsed successfully as:", theInt)
				}

				// reverse operation: vn = acc + theInt
				// reverse operation: vn - theInt = acc
				for _, vn := range validNumbers {
					newValidNumbers = append(newValidNumbers, vn - theInt)
				}
			}
	
			operationParts = strings.Split(operation, " - ")
			if len(operationParts) > 1 {
				theInt, err := strconv.Atoi(operationParts[0])
				if err != nil {
					fmt.Println("Conversion error:", err)
				} else {
					fmt.Println("parsed successfuly as:", theInt)
				}

				// reverse operation: vn = theInt - acc
				// reverse operation: vn - theInt = -1 * acc
				// (vn - theInt) * -1 = acc
				for _, vn := range validNumbers {
					newValidNumbers = append(newValidNumbers, (vn - theInt) * -1)
				}
			}

			slices.Sort(newValidNumbers)
			newValidNumbers = slices.Compact(newValidNumbers)
			validNumbers = newValidNumbers

		}
	
		i--
		fmt.Printf("\n\n")
	}

	return validNumbers
}


func condition_met(acc int, comparator string, comparandInt int) bool {
	var conditionMet bool

	switch comparator {
	case ">":
		conditionMet = (acc > comparandInt)
	case "<":
		conditionMet = (acc < comparandInt)
	}

	return conditionMet
}

func process_line(acc int, line string) int {
	fmt.Println("processing line", line, "acc=", acc)

	if strings.Contains(line, "if") {
		parts := strings.Split(line, " if ")
		if len(parts) < 2 {
			panic("bad line")
		}

		operation := parts[0]
		condition := parts[1]
		fmt.Println("parsed as conditional with condition=", condition, "operation=", operation)

		conditionParts := strings.Split(condition, " ")
		if len(conditionParts) < 3 {
			panic("bad condition")
		}
		comparator, comparandInt := parse_condition(condition)

		var conditionMet = condition_met(acc, comparator, comparandInt)

		if conditionMet {
			fmt.Println("condition", condition, "met")
			acc = process_line(acc, operation)
			return acc
		} else {
			fmt.Println("condition", condition, "not met")
		}
	} else {
		parts := strings.Split(line, " = ")
		operation := parts[1]

		fmt.Println("parsed as non-conditional, want to execute", operation)

		operationParts := strings.Split(operation, " + ")
		if len(operationParts) > 1 {
			theInt, err := strconv.Atoi(operationParts[1])
			if err != nil {
				fmt.Println("Conversion error:", err)
			} else {
				fmt.Println("parsed successfuly as:", theInt)
			}
			return acc + theInt
		}

		operationParts = strings.Split(operation, " - ")
		if len(operationParts) > 1 {
			theInt, err := strconv.Atoi(operationParts[0])
			if err != nil {
				fmt.Println("Conversion error:", err)
			} else {
				fmt.Println("parsed successfuly as:", theInt)
			}
			return theInt - acc
		}

		errMsg := fmt.Sprintf("operation %s didnt match addition or subtraction", operation)
		panic(errMsg)
	}

	// wtf
	return acc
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

	desiredEndValue := 2026
	possibleInts := reverse_lines(lines, desiredEndValue)

	fmt.Printf("there are %d possible integers: %+v", len(possibleInts), possibleInts)
}
