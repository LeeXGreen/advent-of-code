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
	switch button.Operation {
	case OperationType:
		if currentString == "0" {
			return strconv.Itoa(button.OperandOne)
		} else {
			parts := []string{currentString, strconv.Itoa(button.OperandOne)}
			return strings.Join(parts, "")
		}
	case OperationMultiply:
		if currentString == "0" {
			return "0"
		} else {
			num, err := strconv.Atoi(currentString)
			if err != nil {
				fmt.Println("Conversion error:", err)
			}

			return strconv.Itoa(num * button.OperandOne)
		}
	case OperationDivide:
		if currentString == "0" {
			return "0"
		} else {
			num, err := strconv.Atoi(currentString)
			if err != nil {
				fmt.Println("Conversion error:", err)
			}

			return strconv.Itoa(num / button.OperandOne)
		}
	case OperationReplace:
		stringOne := strconv.Itoa(button.OperandOne)
		stringTwo := strconv.Itoa(button.OperandTwo)
		return strings.ReplaceAll(currentString, stringOne, stringTwo)
	case OperationOctal:
		num, err := strconv.Atoi(currentString)
		if err != nil {
			fmt.Println("Conversion error:", err)
		}

		return fmt.Sprintf("%o", num)
	case OperationBackspace:
		if currentString == "0" || len(currentString) == 1 {
			return "0"
		} else {
			position := len(currentString) - 1
			trimmedString := currentString[:position]
			return trimmedString
		}
	}

	return currentString
}

// Map applies function f to each element of slice s and returns a new slice.
func Map[T any, U any](s []T, f func(T) U) []U {
	result := make([]U, len(s))
	for i, v := range s {
		result[i] = f(v)
	}
	return result
}

func record_number_reached(seen map[int]string, currentString string, buttons []Button) {
	if len(buttons) > 3 {
		panic(fmt.Sprintf("how did you press more than three buttons, len=%d", len(buttons)))
	}
	num, err := strconv.Atoi(currentString)
	if err != nil {
		fmt.Println("Conversion error:", err)
	}
	_, ok := seen[num]
	if !ok {
		descriptions := Map(buttons, func(b Button) string { return b.Description })
		seen[num] = strings.Join(descriptions, " ")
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

	var seen = make(map[int]string)

	record_number_reached(seen, "0", []Button{})

	for _, buttonOne := range buttons {

		var currentString = "0"
		firstString := pressButton(currentString, buttonOne)
		record_number_reached(seen, firstString, []Button{buttonOne})
		fmt.Printf("startString=%s button=%v currentString=%s\n", currentString, buttonOne, firstString)

		for _, buttonTwo := range buttons {
			secondString := pressButton(firstString, buttonTwo)
			record_number_reached(seen, secondString, []Button{buttonOne, buttonTwo})
			fmt.Printf("firstString=%s buttonTwo=%v secondString=%s\n", firstString, buttonTwo, secondString)

			for _, buttonThree := range buttons {
				thirdString := pressButton(secondString, buttonThree)
				record_number_reached(seen, thirdString, []Button{buttonOne, buttonTwo, buttonThree})
				fmt.Printf("secondString=%s buttonThree=%v thirdString=%s\n", secondString, buttonThree, thirdString)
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
