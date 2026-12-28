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

type DiskLocation struct {
	empty  bool
	fileNo int
}

func read_lines_from_file(filename string) []string {
	file, err := os.Open(filename)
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

	return lines
}

func defrag(diskLocations []DiskLocation) {
	// act in place on diskLocations
	leftPtr := 0
	rightPtr := len(diskLocations) - 1

	// walk leftPtr up until we find empty space
	for diskLocations[leftPtr].empty == false {
		leftPtr++
	}
	// walk rightPtr down until we find non-empty space
	for diskLocations[rightPtr].empty == true {
		rightPtr--
	}

	for leftPtr < rightPtr {
		tmp := diskLocations[rightPtr]
		diskLocations[rightPtr] = diskLocations[leftPtr]
		diskLocations[leftPtr] = tmp

		leftPtr++
		rightPtr--

		// walk leftPtr up until we find empty space
		for diskLocations[leftPtr].empty == false {
			leftPtr++
		}
		// walk rightPtr down until we find non-empty space
		for diskLocations[rightPtr].empty == true {
			rightPtr--
		}
	}
}

func main() {
	// 1. Open the file
	fn := os.Args[1]
	lines := read_lines_from_file(fn)

	for _, line := range lines {
		diskLocations := make([]DiskLocation, 0)
		parsingFile := true
		fileId := 0
		for _, c := range line {
			theInt, err := strconv.Atoi(string(c))
			if err != nil {
				errMsg := fmt.Sprintf("Conversion error %+v", err)
				panic(errMsg)
			}
			if parsingFile {
				for i := 0; i < theInt; i++ {
					loc := DiskLocation{empty: false, fileNo: fileId}
					diskLocations = append(diskLocations, loc)
				}

				parsingFile = false
			} else {
				for i := 0; i < theInt; i++ {
					loc := DiskLocation{empty: true, fileNo: -1}
					diskLocations = append(diskLocations, loc)
				}

				parsingFile = true
				fileId++
			}
		}

		fmt.Printf("%+v", diskLocations)

		defrag(diskLocations)

		fmt.Println("\n\n")

		fmt.Printf("%+v", diskLocations)

		checkSum := 0

		for i, dl := range diskLocations {
			if dl.empty == false {
				thisProduct := i * dl.fileNo
				checkSum += thisProduct
			}
		}

		fmt.Println("\n")
		fmt.Println("Part 1 Answer:", checkSum)
	}
}
