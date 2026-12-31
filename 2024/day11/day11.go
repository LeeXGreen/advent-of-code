package main

import (
	"bufio"
	//"cmp"
	"fmt"
	"log"
	"os"
	//"slices"
	//"regexp"
	"runtime/pprof"
	"strconv"
	//"strings"
)

type StatsTracker struct {
	hits   int
	misses int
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

func read_stones_from_lines(lines []string) []int {
	rv := make([]int, 0)
	currentRunes := make([]rune, 0)

	line := lines[0]
	for _, c := range line {
		if c == ' ' {
			theInt, err := strconv.Atoi(string(currentRunes))
			if err != nil {
				fmt.Println("Conversion error:", err)
			}

			rv = append(rv, theInt)
			currentRunes = make([]rune, 0)
		} else {
			currentRunes = append(currentRunes, c)
		}
	}

	if len(currentRunes) > 0 {
		theInt, err := strconv.Atoi(string(currentRunes))
		if err != nil {
			fmt.Println("Conversion error:", err)
		}

		rv = append(rv, theInt)
	}

	return rv
}

func fastSplit(str string, memo map[string][]int, stats *StatsTracker) []int {
	var leftInt, rightInt int
	var err error

	val, ok := memo[str]
	if ok {
		stats.hits++

		leftInt = val[0]
		rightInt = val[1]
	} else {
		stats.misses++

		leftIndex := len(str) / 2

		leftHalf := str[:leftIndex]
		rightHalf := str[leftIndex:]

		//fmt.Println("splitting", str, "into", leftHalf, "and", rightHalf)

		leftInt, err = strconv.Atoi(leftHalf)
		if err != nil {
			fmt.Println("Conversion error:", err)
		}

		rightInt, err = strconv.Atoi(rightHalf)
		if err != nil {
			fmt.Println("Conversion error:", err)
		}

		memo[str] = []int{leftInt, rightInt}
	}

	return []int{leftInt, rightInt}
}

func numDigits(n int) int {
	if n < 0 {
		if n == -9223372036854775808 { // math.MinInt64
			return 19
		}
		n = -n
	}
	switch {
	case n < 10:
		return 1
	case n < 100:
		return 2
	case n < 1000:
		return 3
	case n < 10000:
		return 4
	case n < 100000:
		return 5
	case n < 1000000:
		return 6
	case n < 10000000:
		return 7
	case n < 100000000:
		return 8
	case n < 1000000000:
		return 9
	case n < 10000000000:
		return 10
	case n < 100000000000:
		return 11
	case n < 1000000000000:
		return 12
	case n < 10000000000000:
		return 13
	case n < 100000000000000:
		return 14
	case n < 1000000000000000:
		return 15
	case n < 10000000000000000:
		return 16
	case n < 100000000000000000:
		return 17
	case n < 1000000000000000000:
		return 18
	default:
		return 19
	}
}

func blink(stonesArray []int, memo map[string][]int, stats *StatsTracker) []int {
	rv := make([]int, 0, len(stonesArray))

	for _, stoneVal := range stonesArray {
		if stoneVal == 0 {
			rv = append(rv, 1)
		} else {
			digits := numDigits(stoneVal)
			if digits%2 == 0 {
				stoneString := strconv.Itoa(stoneVal)
				ints := fastSplit(stoneString, memo, stats)

				rv = append(rv, ints[0])
				rv = append(rv, ints[1])
			} else {
				rv = append(rv, stoneVal*2024)
			}
		}
	}

	return rv
}

func main() {
	f, err := os.Create("cpu.prof")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	if err := pprof.StartCPUProfile(f); err != nil {
		panic(err)
	}
	defer pprof.StopCPUProfile()

	// 1. Open the file
	fn := os.Args[1]
	lines := read_lines_from_file(fn)
	stonesArray := read_stones_from_lines(lines)

	fmt.Println("Initial arrangement:\n")
	fmt.Println("%+v", stonesArray)

	memo := make(map[string][]int, 0)

	stats := StatsTracker{hits: 0, misses: 0}

	for i := 0; i < 25; i++ {
		stonesArray = blink(stonesArray, memo, &stats)
		var blinkWord string
		if i == 0 {
			blinkWord = "blink"
		} else {
			blinkWord = "blinks"
		}
		fmt.Println("After", i+1, blinkWord)
	}

	//fmt.Println("%+v", stonesArray)

	fmt.Println("Part 1: final arrangement contains", len(stonesArray), "stones")
	for i := 26; i <= 45; i++ {
		stonesArray = blink(stonesArray, memo, &stats)
		fmt.Println("After", i, "blinks")
	}
	fmt.Println("Part 2: final arrangement contains", len(stonesArray), "stones")

	fmt.Println(stats.hits, "hits and", stats.misses, "misses")
}
