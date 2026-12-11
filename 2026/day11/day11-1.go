package main

import (
	"bufio"
	//"cmp"
	"fmt"
	"log"
	"os"
	//"regexp"
	//"slices"
	"strings"
	"strconv"
)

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
		comparator := conditionParts[1]
		comparandStr := conditionParts[2]

		comparandInt, err := strconv.Atoi(comparandStr)
		if err != nil {
			fmt.Println("conversion error:", err)
		}

		var conditionMet bool

		switch comparator {
		case ">":
			conditionMet = (acc > comparandInt)
		case "<":
			conditionMet = (acc < comparandInt)
		}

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

	acc := 2026
	for _, line := range lines {
		acc = process_line(acc, line)
	}

	fmt.Println("acc ended up as", acc)
}
