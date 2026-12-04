package main

import (
	"bufio"
	"cmp"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
)

type Count struct {
	Name  string
	Count int
}

func main() {
	var counts = map[string]Count{}

	// 1. Open the file
	file, err := os.Open("input")
	if err != nil {
		log.Fatal(err)
	}
	// Ensure the file closes when the function exits
	defer file.Close()

	// 2. Create a new Scanner
	scanner := bufio.NewScanner(file)

	// 3. Loop through each line
	for scanner.Scan() {
		line := scanner.Text() // Get the line as a string (newline stripped)
		prevCount, ok := counts[line]
		if ok {
			prevCount.Count = prevCount.Count + 1
			counts[line] = prevCount
		} else {
			prevCount = Count{line, 1}
			counts[line] = prevCount
		}
		fmt.Println(line)
	}

	// 4. Check for errors encountered during scanning
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	exploded := make([]Count, 0)

	// 3.5. examine accumulated counts
	for key, value := range counts {
		fmt.Println("Key:", key, "Value:", value)
		exploded = append(exploded, value)
	}

	slices.SortFunc(exploded, func(a, b Count) int {
		return cmp.Compare(a.Count, b.Count)
	})

	var firstTotal = 0
	var secondTotal = 0

	num, err := strconv.Atoi(exploded[0].Name)
	if err != nil {
		log.Fatal(err)
	}

	firstTotal = num

	num, err = strconv.Atoi(exploded[1].Name)
	if err != nil {
		log.Fatal(err)
	}
	firstTotal = firstTotal * num

	num, err = strconv.Atoi(exploded[2].Name)
	if err != nil {
		log.Fatal(err)
	}
	firstTotal = firstTotal * num

	num, err = strconv.Atoi(exploded[len(exploded)-3].Name)
	if err != nil {
		log.Fatal(err)
	}

	secondTotal = num

	num, err = strconv.Atoi(exploded[len(exploded)-2].Name)
	if err != nil {
		log.Fatal(err)
	}
	secondTotal = secondTotal * num

	num, err = strconv.Atoi(exploded[len(exploded)-1].Name)
	if err != nil {
		log.Fatal(err)
	}
	secondTotal = secondTotal * num

	fmt.Println("")
	fmt.Println(exploded[len(exploded)-3])
	fmt.Println(exploded[len(exploded)-2])
	fmt.Println(exploded[len(exploded)-1])

	fmt.Println(secondTotal)

	fmt.Println("")
	fmt.Println(exploded[0])
	fmt.Println(exploded[1])
	fmt.Println(exploded[2])

	fmt.Println(firstTotal)
	fmt.Println("")

}
