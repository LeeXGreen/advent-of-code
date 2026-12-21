package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"slices"
	//"strconv"
	"strings"
)

type Device struct {
	name string
	outputs []string
}

func parse_line(ln string) Device {
	var name strings.Builder
	var outputs []string
	var currentOutput []rune

	parsingName := true

	saveOutput := func() {
		if len(currentOutput) > 0 {
			outputs = append(outputs, string(currentOutput))
			currentOutput = make([]rune, 0)
		}
	}

	for _, c := range ln {
		if parsingName {
			if c == ':' {
				parsingName = false
			} else {
				name.WriteRune(c)
			}
		} else {
			if c == ' ' {
				saveOutput()
			} else {
				currentOutput = append(currentOutput, c)
			}
		}
	}

	saveOutput()

	return Device{name: name.String(), outputs: outputs}
}



func find_all_paths(storageTable map[string]Device, start, end string) []string {
	currentPath := []string{start}
	paths := make([]string, 0)

	var findAllPaths func(string, string)

	findAllPaths = func(start, end string) {
		startNode := storageTable[start]
		for _, output := range startNode.outputs {
			if output == end {
				currentPath = append(currentPath, output)
				thisPath := strings.Join(currentPath, "-")
				paths = append(paths, thisPath)
				currentPath = currentPath[0:len(currentPath)-1]
			} else if ! slices.Contains(currentPath, output) {
				currentPath = append(currentPath, output)
				findAllPaths(output, end)
				currentPath = currentPath[0:len(currentPath)-1]
			}
		}
	}

	findAllPaths(start, end)

	return paths
}

func main() {
	fn := os.Args[1]

	// 1. Open the file
	file, err := os.Open(fn)
	if err != nil {
		log.Fatal(err)
	}
	// Ensure the file closes when the function exits
	defer file.Close()

	// 2. Create a new Scanner
	scanner := bufio.NewScanner(file)

	lines := make([]string, 0)
	for scanner.Scan() {
		line := scanner.Text() // Get the line as a string (newline stripped)
		lines = append(lines, line)
	}
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	storageTable := make(map[string]Device, len(lines))

	for _, ln := range lines {
		fmt.Println(ln)

		device := parse_line(ln)
		storageTable[device.name] = device

		fmt.Printf("%+v\n", device)
		fmt.Println("\n")
	}

	allPaths := find_all_paths(storageTable, "you", "out")

	fmt.Printf("%+v\n", allPaths)
	fmt.Println("total paths:", len(allPaths))
}
