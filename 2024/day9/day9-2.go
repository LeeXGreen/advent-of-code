package main

import (
	"bufio"
	//"cmp"
	"fmt"
	"log"
	"math"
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

func defrag_part2(diskLocations []DiskLocation) {
	// act in place on diskLocations
	rightPtr := len(diskLocations) - 1

	// walk rightPtr down until we find non-empty space
	for diskLocations[rightPtr].empty == true {
		rightPtr--
	}

	lastSeen := math.Inf(1)

	for rightPtr > 0 {
		if diskLocations[rightPtr].empty == true {
			panic("expected this not to be true")
		}

		fileNo := diskLocations[rightPtr].fileNo
		if float64(fileNo) >= lastSeen {
			//we must be looking at one we already compacted, so skip it
			rightPtr--
			continue
		}
		lastSeen = float64(fileNo)
		fmt.Println("working on file", diskLocations[rightPtr].fileNo)

		// we found a file
		// figure out how big that file is
		fileStartPtr := rightPtr
		for fileStartPtr >= 0 && diskLocations[fileStartPtr].fileNo == fileNo {
			fileStartPtr--
		}
		// the start of the file is now fileStartPtr+1
		fileSize := rightPtr - fileStartPtr
		fmt.Println("file", fileNo, "is", fileSize, "blocks in size")

		// find empty space, walking from 0 until rightPtr
		leftPtr := 0
		FileSwap:
		for leftPtr <= fileStartPtr {
			// walk leftPtr up until we find empty space
			for diskLocations[leftPtr].empty == false {
				leftPtr++
				if leftPtr > fileStartPtr {
					break FileSwap
				}
			}

			// figure out how big that empty space is
			spaceEndPtr := leftPtr
			for diskLocations[spaceEndPtr].empty == true {
				spaceEndPtr++
			}
			// the end of the space is now spaceEndPtr-1
			spaceSize := spaceEndPtr - leftPtr
			//fmt.Println("found empty space of size", spaceSize)

			// if it's big enough, write it in
			if spaceSize >= fileSize {
				fmt.Println("swapping from", leftPtr, "to", rightPtr)
				for i := 0; i < fileSize; i++ {
					//fmt.Println("swapping locations at", leftPtr, "and", rightPtr)

					tmp := diskLocations[leftPtr]
					diskLocations[leftPtr] = diskLocations[rightPtr]
					diskLocations[rightPtr] = tmp

					leftPtr++
					rightPtr--
				}
				break FileSwap
			} else {
				leftPtr++
				// walk leftPtr up until we find empty space
				for diskLocations[leftPtr].empty == false {
					leftPtr++
					if leftPtr > fileStartPtr {
						break FileSwap
					}
				}
			}
		}

		if leftPtr > fileStartPtr {
			fmt.Println("file", fileNo, "is unswappable")
		}


		// if we get to here, this file is unswappable, so move to the next one
		rightPtr = fileStartPtr
		// walk rightPtr down until we find non-empty space
		for rightPtr >= 0 && diskLocations[rightPtr].empty == true {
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

		//fmt.Printf("%+v", diskLocations)

		defrag_part2(diskLocations)

		fmt.Println("\n\n")

		//fmt.Printf("%+v", diskLocations)

		checkSum := 0

		for i, dl := range diskLocations {
			if dl.empty == false {
				thisProduct := i * dl.fileNo
				checkSum += thisProduct
			}
		}

		fmt.Println("\n")
		fmt.Println("Part 2 Answer:", checkSum)
	}
}
