package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

type Device struct {
	name    string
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

// count_paths returns the number of distinct paths from `from` to `to`.
// The graph is a DAG, so memoizing per node is safe: every path visits each
// node at most once, and subpath counts simply add up.
func count_paths(storageTable map[string]Device, from, to string) uint64 {
	memo := make(map[string]uint64)

	var visit func(string) uint64
	visit = func(u string) uint64 {
		if u == to {
			return 1
		}
		if c, ok := memo[u]; ok {
			return c
		}
		var total uint64
		for _, v := range storageTable[u].outputs {
			total += visit(v)
		}
		memo[u] = total
		return total
	}

	return visit(from)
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
		device := parse_line(ln)
		storageTable[device.name] = device
	}

	// A valid path must visit both "dac" and "fft". Because the graph is a
	// DAG, each appears at most once per path, so the two visit orders are
	// disjoint and the segments multiply:
	//   svr -> dac -> fft -> out   plus   svr -> fft -> dac -> out
	dacFirst := count_paths(storageTable, "svr", "dac") *
		count_paths(storageTable, "dac", "fft") *
		count_paths(storageTable, "fft", "out")
	fftFirst := count_paths(storageTable, "svr", "fft") *
		count_paths(storageTable, "fft", "dac") *
		count_paths(storageTable, "dac", "out")

	fmt.Println("dac first:", dacFirst)
	fmt.Println("fft first:", fftFirst)
	fmt.Println("total paths:", dacFirst+fftFirst)
}