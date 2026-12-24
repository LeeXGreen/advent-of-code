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
	"strings"
)

func split_on_pipe_and_make_ints(ruleLine string) Pair {
	parts := strings.Split(ruleLine, "|")
	firstInt, err := strconv.Atoi(parts[0])
	if err != nil {
		fmt.Println("Conversion error:", err)
	}
	secondInt, err := strconv.Atoi(parts[1])
	if err != nil {
		fmt.Println("Conversion error:", err)
	}

	return Pair{before:firstInt, after:secondInt}
}

func split_and_parse(manualLine string) []int {
	parts := strings.Split(manualLine, ",")
	ints := make([]int, 0, len(parts))

	for _, pt := range parts {
		i, err := strconv.Atoi(pt)
		if err != nil {
			fmt.Println("Conversion error:", err)
		}
		ints = append(ints, i)
	}

	return ints
}

type Pair struct {
	before int
	after int
}

func reorder_to_be_legal(ints []int, dictionary map[Pair]bool) []int {
	for i := 0; i < len(ints); i++ {
		for j := i+1; j < len(ints); j++ {
			pair := Pair{before: ints[i], after: ints[j]}
			_, haveRule := dictionary[pair]
			if !haveRule {
				ints[j] = pair.before
				ints[i] = pair.after
			}
		}
	}

	return ints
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

	ruleLines := make([]string, 0)
	manualLines := make([]string, 0)
	inRules := true

	// 3. Loop through each line
	for scanner.Scan() {
		line := scanner.Text() // Get the line as a string (newline stripped)

		if strings.TrimSpace(line) == "" {
			inRules = false
			continue
		} else {
			if inRules {
				ruleLines = append(ruleLines, line)
			} else {
				manualLines = append(manualLines, line)
			}
		}
	}
	// 4. Check for errors encountered during scanning
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	/*beforeDictionary := make(map[int][]int, 0)
	afterDictionary := make(map[int][]int, 0)*/

	dictionary := make(map[Pair]bool, 0)
	for _, ruleLine := range ruleLines {
		// split the string on "|"
		pair := split_on_pipe_and_make_ints(ruleLine)

		/*
		_, ok := afterDictionary[pair.before]
		if !ok {
			afterDictionary[pair.before] = make([]int, 0, 1)
		}
		afterDictionary[pair.before] = append(afterDictionary[pair.before], pair.after)

		_, ok = beforeDictionary[pair.after]
		if !ok {
			beforeDictionary[pair.after] = make([]int, 0, 1)
		}
		beforeDictionary[pair.after] = append(beforeDictionary[pair.after], pair.before)
		*/

		dictionary[pair] = true
	}

	/*fmt.Println("before: %+v", beforeDictionary)
	fmt.Println("after: %+v", afterDictionary)*/
	fmt.Println("all: %+v", dictionary)

	sum := 0
	part_two_sum := 0

	for _, manualLine := range manualLines {
		fmt.Println("checking", manualLine)
		ints := split_and_parse(manualLine)	 

		valid := true

		for i := 0; i < len(ints); i++ {
			for j := i+1; j < len(ints); j++ {
				pair := Pair{before: ints[i], after: ints[j]}
				_, haveRule := dictionary[pair]
				if !haveRule {
					// invalid
					valid = false
				}
			}
		}

		if valid {
			// valid
			middleIndex := len(ints) / 2
			middleNumber := ints[middleIndex]
			sum += middleNumber
		} else {
			newInts := reorder_to_be_legal(ints, dictionary)

			middleIndex := len(newInts) / 2
			middleNumber := ints[middleIndex]
			part_two_sum += middleNumber
		}
	}

	fmt.Println("part 1 middle number sum is", sum)
	fmt.Println("part 2 middle number sum is", part_two_sum)
}
