package main

import (
	"bufio"
	//"cmp"
	"fmt"
	"log"
	"os"
	//"slices"
	"regexp"
	"strconv"
	//"strings"
)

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

	spaces := regexp.MustCompile(`\s+`)

	firstList := make([]int, 0)
	secondList := make([]int, 0)

	// 3. Loop through each line
	for scanner.Scan() {
		line := scanner.Text() // Get the line as a string (newline stripped)

		fmt.Println(line)
		splitted := spaces.Split(line, -1)

		if len(splitted) == 2 {
			firstInt, err := strconv.Atoi(splitted[0])
			if err != nil {
				fmt.Println("Conversion error:", err)
			}
			secondInt, err := strconv.Atoi(splitted[1])
			if err != nil {
				fmt.Println("Conversion error:", err)
			}

			firstList = append(firstList, firstInt)
			secondList = append(secondList, secondInt)
		} else {

		}

		//fmt.Printf("%+v\n", splitted)
	}
	// 4. Check for errors encountered during scanning
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	sum := 0

	secondCount := make(map[int]int, 0)
	for _, second := range secondList {
		secondCount[second]++
	}

	for i := 0; i < len(firstList); i++ {
		firstNum := firstList[i]
		countInSecond, ok := secondCount[firstNum]
		if ok {
			sum += firstNum * countInSecond
		}
	}

	fmt.Println("final sum is", sum)
}

func absInt(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
