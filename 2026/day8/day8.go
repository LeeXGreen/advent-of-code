package main

import (
	"bytes"
	"bufio"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"regexp"
	"strconv"
	"strings"
)

type StepPosition struct {
	Start int
	End   int

	SourceStart int
	SourceEnd   int

	StepNum int
}

func find_step(stepCount []StepPosition, position int) StepPosition {
	for _, step := range stepCount {
		if step.Start <= position && step.End >= position {
			return step
		}
	}

	panic("bro wtf")
}

func char_at_position(originalSeed string, positions map[int]rune, stepCount []StepPosition, position int) rune {
	char, ok := positions[position]
	if ok {
		return char
	} else {
		// figure out what index this index is derived from and recurse
		step := find_step(stepCount, position)
		fmt.Printf("attempting to determine %d and we think it is in step %+v\n", position, step)

		// 0-indexed
		positionWithinStep := position - step.Start
		positionWithinSource := step.SourceEnd - positionWithinStep

		fmt.Println("we determined that it was at position", positionWithinSource)

		char = char_at_position(originalSeed, positions, stepCount, positionWithinSource)
		positions[position] = char

		return char
	}
}

func sparse_algorithm(originalSeed string, passwordStart int, passwordLength int) string {
	stepCount := build_stepCount(originalSeed, passwordStart, passwordLength)
	positions := make(map[int]rune)

	for i, c := range originalSeed {
		positions[i] = c
	}

	var sb strings.Builder

	for i := passwordStart - 1; i < passwordStart-1+passwordLength; i++ {
		sb.WriteRune(char_at_position(originalSeed, positions, stepCount, i))
	}

	return sb.String()
}

func filename_for_serialization(originalSeed string, passwordStart int, passwordLength int) string {
	filename := fmt.Sprintf("stepCount-seed-%s-start-%d-length-%d", originalSeed, passwordStart, passwordLength)
	return filename

}

func unserialize_stepCount(filename string) []StepPosition {
	var buf bytes.Buffer

	file, err := os.Open(filename)
	if err != nil {
		return nil
	}
	defer file.Close()

	_, err = buf.ReadFrom(file)
	if err != nil {
		log.Fatal(err)
	}

	// Deserialize
	var decodedSteps []StepPosition

	decoder := gob.NewDecoder(&buf)
	err = decoder.Decode(&decodedSteps)
	if err != nil {
		log.Fatal(err)
	}

	return decodedSteps
}

func serialize_stepCount(stepCount []StepPosition, filename string) {
	var buf bytes.Buffer
	if err := gob.NewEncoder(&buf).Encode(stepCount); err != nil {
		panic(err)
	}

	err := os.WriteFile(filename, buf.Bytes(), 0644)
	if err != nil {
		log.Fatal(err)
	}
}

func build_stepCount(originalSeed string, passwordStart int, passwordLength int) []StepPosition {
	filename := filename_for_serialization(originalSeed, passwordStart, passwordLength)
	stepCount := unserialize_stepCount(filename)
	if stepCount != nil {
		return stepCount
	}

	stepCount = make([]StepPosition, 0)
	step := 1
	startIndex := len(originalSeed)
	endIndex := 0

	for endIndex < passwordStart+passwordLength {
		// inclusive
		endIndex = startIndex + (step - 1)

		sourceStartIndex := step - 1
		// inclusive
		sourceEndIndex := sourceStartIndex + step - 1

		sp := StepPosition{Start: startIndex, End: endIndex, SourceStart: sourceStartIndex, SourceEnd: sourceEndIndex, StepNum: step}
		stepCount = append(stepCount, sp)
		startIndex = endIndex + 1

		if step%1000 == 0 {
			fmt.Println("finished step", step, "end index is", endIndex, "ratio is", float64(endIndex)/float64(passwordStart))
		}
		step++
	}

	//fmt.Printf("%+v", stepCount)

	serialize_stepCount(stepCount, filename)

	return stepCount
}

func reverseString(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

func extend_and_extract(originalSeed string, passwordStart int, passwordLength int) string {
	password := originalSeed
	step := 1

	for len(password) < passwordStart+passwordLength {
		startIndex := step - 1
		endIndex := startIndex + step
		substring := password[startIndex:endIndex]
		reversed := reverseString(substring)

		strs := []string{password, reversed}
		password = strings.Join(strs, "")

		fmt.Println(len(password))

		step++
	}

	startIndex := passwordStart - 1
	endIndex := startIndex + passwordLength
	return password[startIndex:endIndex]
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

	var originalSeed string
	var passwordStart int
	var passwordLength int
	var shift int

	seedRegexp := regexp.MustCompile(`Seed: (\w+)`)
	startRegexp := regexp.MustCompile(`Password start: (\d+)`)
	lengthRegexp := regexp.MustCompile(`Password length: (\d+)`)
	shiftRegexp := regexp.MustCompile(`Shift: (\d+)`)

	// 3. Loop through each line
	for scanner.Scan() {
		line := scanner.Text() // Get the line as a string (newline stripped)
		seedSubmatches := seedRegexp.FindStringSubmatch(line)
		if len(seedSubmatches) > 0 {
			originalSeed = seedSubmatches[1]
			continue
		}

		startSubmatches := startRegexp.FindStringSubmatch(line)
		if len(startSubmatches) > 0 {
			num, err := strconv.Atoi(startSubmatches[1])
			if err != nil {
				fmt.Println("Conversion error:", err)
			}
			passwordStart = num
			continue
		}

		lengthSubmatches := lengthRegexp.FindStringSubmatch(line)
		if len(lengthSubmatches) > 0 {
			num, err := strconv.Atoi(lengthSubmatches[1])
			if err != nil {
				fmt.Println("Conversion error:", err)
			}
			passwordLength = num
			continue
		}

		shiftSubmatches := shiftRegexp.FindStringSubmatch(line)
		if len(shiftSubmatches) > 0 {
			num, err := strconv.Atoi(shiftSubmatches[1])
			if err != nil {
				fmt.Println("Conversion error:", err)
			}
			shift = num
			continue
		}
	}

	// 4. Check for errors encountered during scanning
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	fmt.Println("Seed is:", originalSeed)
	fmt.Println("Start is:", passwordStart)
	fmt.Println("Length is:", passwordLength)
	fmt.Println("Shift is: ", shift)

	password := extend_and_extract(originalSeed, passwordStart, passwordLength)
	password_sparse := sparse_algorithm(originalSeed, passwordStart, passwordLength)
	fmt.Println("Password is:", password)
	fmt.Println("Password from sparse is:", password_sparse)
	if password != password_sparse {
		panic("mismatch")
	}

	password2 := sparse_algorithm(originalSeed, passwordStart+shift, passwordLength)
	fmt.Println("Second password is:", password2)
}
