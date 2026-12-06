package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"
)

type ButtonOperation int

const (
	OperationUnknown ButtonOperation = iota
	OperationType
	OperationMultiply
	OperationDivide
	OperationReplace
	OperationOctal
	OperationBackspace
)

func (bo ButtonOperation) String() string {
	switch bo {
	case OperationType:
		return "Type"
	case OperationMultiply:
		return "Multiply"
	case OperationDivide:
		return "Divide"
	case OperationReplace:
		return "Replace"
	case OperationOctal:
		return "Octal"
	case OperationBackspace:
		return "Backspace"
	default:
		return "unknown"
	}
}

type Button struct {
	Description string
	Operation   ButtonOperation
	OperandOne  int
	OperandTwo  int
}

func buildButton(buttonString string) Button {
	var firstChar, _ = utf8.DecodeRuneInString(buttonString[0:])

	if buttonString == "oct" {
		return Button{Description: buttonString, Operation: OperationOctal}
	} else if buttonString == "bksp" {
		return Button{Description: buttonString, Operation: OperationBackspace}
	} else if firstChar == '*' {
		operand := buttonString[1:]
		num, err := strconv.Atoi(operand)
		if err != nil {
			fmt.Println("Conversion error:", err)
		}

		return Button{Description: buttonString, Operation: OperationMultiply, OperandOne: num}
	} else if firstChar == '/' {
		operand := buttonString[1:]
		num, err := strconv.Atoi(operand)
		if err != nil {
			fmt.Println("Conversion error:", err)
		}

		return Button{Description: buttonString, Operation: OperationDivide, OperandOne: num}
	} else if len(buttonString) == 1 {
		operand := buttonString
		num, err := strconv.Atoi(operand)
		if err != nil {
			fmt.Println("Conversion error:", err)
		}

		return Button{Description: buttonString, Operation: OperationType, OperandOne: num}

	} else {
		// only possibility left is replace
		operandOne := buttonString[0]
		numOne, errOne := strconv.Atoi(string(operandOne))
		if errOne != nil {
			fmt.Println("Conversion error:", errOne)
		}

		operandTwo := buttonString[len(buttonString)-1]
		numTwo, errTwo := strconv.Atoi(string(operandTwo))
		if errTwo != nil {
			fmt.Println("Conversion error:", errTwo)
		}

		return Button{Description: buttonString, Operation: OperationReplace, OperandOne: numOne, OperandTwo: numTwo}
	}
}

func pressButton(currentString string, button Button) string {
	var potentialOutput string

	switch button.Operation {
	case OperationType:
		if currentString == "0" {
			potentialOutput = strconv.Itoa(button.OperandOne)
		} else {
			parts := []string{currentString, strconv.Itoa(button.OperandOne)}
			potentialOutput = strings.Join(parts, "")
		}
	case OperationMultiply:
		if currentString == "0" {
			potentialOutput = "0"
		} else {
			num, err := strconv.Atoi(currentString)
			if err != nil {
				fmt.Println("Conversion error:", err)
			}

			potentialOutput = strconv.Itoa(num * button.OperandOne)
		}
	case OperationDivide:
		if currentString == "0" {
			potentialOutput = "0"
		} else {
			num, err := strconv.Atoi(currentString)
			if err != nil {
				fmt.Println("Conversion error:", err)
			}

			potentialOutput = strconv.Itoa(num / button.OperandOne)
		}
	case OperationReplace:
		stringOne := strconv.Itoa(button.OperandOne)
		stringTwo := strconv.Itoa(button.OperandTwo)
		potentialOutput = strings.ReplaceAll(currentString, stringOne, stringTwo)
	case OperationOctal:
		num, err := strconv.Atoi(currentString)
		if err != nil {
			fmt.Println("Conversion error:", err)
		}

		potentialOutput = fmt.Sprintf("%o", num)
	case OperationBackspace:
		if currentString == "0" || len(currentString) == 1 {
			potentialOutput = "0"
		} else {
			position := len(currentString) - 1
			trimmedString := currentString[:position]
			potentialOutput = trimmedString
		}
	}

	if len(potentialOutput) > 4 {
		return currentString
	} else {
		return potentialOutput
	}
}

// Map applies function f to each element of slice s and returns a new slice.
func Map[T any, U any](s []T, f func(T) U) []U {
	result := make([]U, len(s))
	for i, v := range s {
		result[i] = f(v)
	}
	return result
}

func record_number_reached(seen map[int]bool, currentString string) {
	num, err := strconv.Atoi(currentString)
	if err != nil {
		fmt.Println("Conversion error:", err)
	}
	_, ok := seen[num]
	if !ok {
		seen[num] = true
	}
}

func record_number_attempted(explored map[int]map[Button]int, currentString string, button Button, result string) {
	num, err := strconv.Atoi(currentString)
	if err != nil {
		fmt.Println("Conversion error:", err)
	}
	submap := explored[num]
	_, ok := submap[button]
	if !ok {
		num, err := strconv.Atoi(result)
		if err != nil {
			fmt.Println("Conversion error:", err)
		}
		submap[button] = num
	}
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

	var buttons []Button

	// 3. Loop through each line
	for scanner.Scan() {
		line := scanner.Text() // Get the line as a string (newline stripped)
		insideBrackets := false

		var currentButton strings.Builder

		// parse the line -- each [block] is a button
		for _, r := range line {
			if r == '[' && !insideBrackets {
				insideBrackets = true
			} else if insideBrackets {
				if r == ']' {
					buttonString := currentButton.String()
					//fmt.Println("buttonString=", buttonString)

					button := buildButton(buttonString)
					buttons = append(buttons, button)

					insideBrackets = false
					currentButton.Reset()
				} else {
					currentButton.WriteRune(r)
				}
			}
		}
	}

	// 4. Check for errors encountered during scanning
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	fmt.Println(buttons)

	seen := make(map[int]bool)
	explored := make(map[int]map[Button]int)

	queue := []string{"0"}
	record_number_reached(seen, "0")

	for len(queue) > 0 {
		currentString := queue[0]
		queue = queue[1:]

		currentInt, err := strconv.Atoi(currentString)
		if err != nil {
			fmt.Println("Conversion error:", err)
		}

		submap, ok := explored[currentInt]
		if !ok {
			submap = make(map[Button]int)
			explored[currentInt] = submap
		}

		for _, buttonToPress := range buttons {
			newString := pressButton(currentString, buttonToPress)
			newInt, err := strconv.Atoi(newString)
			if err != nil {
				fmt.Println("Conversion error:", err)
			}
			record_number_attempted(explored, currentString, buttonToPress, newString)

			_, ok = seen[newInt]
			if !ok {
				record_number_reached(seen, newString)
				queue = append(queue, newString)
			}
		}
	}

	fmt.Printf("%v", seen)
	fmt.Println("")

	valid := 0
	sum := 0
	for num, route := range seen {
		valid += 1
		sum += num

		fmt.Printf("%d : %s\n\n", num, route)
	}

	fmt.Printf("saw %d distinct ints summing to %d", valid, sum)
}
