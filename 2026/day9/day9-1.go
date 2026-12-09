package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"slices"
)

type Trinary int

const (
	TriFalse Trinary = iota
	TriTrue
	TriUnknown
)

func (t Trinary) String() string {
	switch t {
	case TriUnknown:
		return "unknown"
	case TriFalse:
		return "false"
	case TriTrue:
		return "true"
	default:
		return "wtfm8"
	}
}

func is_already_set(c rune) bool {
	runes := []rune{'#', '|', '-', 'F', '7', 'L', 'J'}
	return slices.Contains(runes, c)
}

func provides_top_trace(c rune) bool {
	runes := []rune{'|', 'F', '7'}
	return slices.Contains(runes, c)
}

func provides_bottom_trace(c rune) bool {
	runes := []rune{'|', 'L', 'J'}
	return slices.Contains(runes, c)
}

func provides_left_trace(c rune) bool {
	runes := []rune{'-', 'L', 'F'}
	return slices.Contains(runes, c)
}

func provides_right_trace(c rune) bool {
	runes := []rune{'-', '7', 'J'}
	return slices.Contains(runes, c)
}

func deduce_at_location(graphData []string, x int, y int) rune {
	haveLeft := TriUnknown
	haveRight := TriUnknown
	haveTop := TriUnknown
	haveBottom := TriUnknown

	//fmt.Println("deducing at", x, y)

	// we can't deduce something already set
	thisSquare := rune(graphData[y][x])
	//fmt.Printf("This square is: %c\n", thisSquare)
	if is_already_set(thisSquare) {
		return rune(0)
	}

	// okay, we know we have a damaged trace. let's inspect our neighbors
	topNeighbor := 'X'
	if y > 0 {
		topNeighbor = rune(graphData[y-1][x])
		if is_already_set(topNeighbor) {
			if provides_top_trace(topNeighbor) {
				haveTop = TriTrue
			} else {
				haveTop = TriFalse
			}
		}
	} else {
		haveTop = TriFalse
	}

	bottomNeighbor := 'X'
	if y < len(graphData)-1 {
		bottomNeighbor = rune(graphData[y+1][x])
		if is_already_set(bottomNeighbor) {
			if provides_bottom_trace(bottomNeighbor) {
				haveBottom = TriTrue
			} else {
				haveBottom = TriFalse
			}
		}
	} else {
		haveBottom = TriFalse
	}

	leftNeighbor := 'X'
	if x > 0 {
		leftNeighbor = rune(graphData[y][x-1])
		if is_already_set(leftNeighbor) {
			if provides_left_trace(leftNeighbor) {
				haveLeft = TriTrue
			} else {
				haveLeft = TriFalse
			}
		}
	} else {
		haveLeft = TriFalse
	}

	rightNeighbor := 'X'
	if x < len(graphData[0])-1 {
		rightNeighbor = rune(graphData[y][x+1])
		if is_already_set(rightNeighbor) {
			if provides_right_trace(rightNeighbor) {
				haveRight = TriTrue
			} else {
				haveRight = TriFalse
			}
		}
	} else {
		haveRight = TriFalse
	}

	//fmt.Printf(" %c \n", topNeighbor)
	//fmt.Printf("%c%c%c\n", leftNeighbor, thisSquare, rightNeighbor)
	//fmt.Printf(" %c \n", bottomNeighbor)

	//fmt.Printf("top=%v bottom=%v left=%v right=%v\n", haveTop, haveBottom, haveLeft, haveRight)

	if haveTop == TriTrue && haveBottom == TriTrue && haveLeft != TriTrue && haveRight != TriTrue {
		return '|'
	} else if haveLeft == TriTrue && haveRight == TriTrue && haveTop != TriTrue && haveBottom != TriTrue {
		return '-'
	} else if haveTop == TriTrue && haveLeft == TriTrue && haveBottom != TriTrue && haveRight != TriTrue {
		return 'J'
	} else if haveTop == TriTrue && haveRight == TriTrue && haveBottom != TriTrue && haveLeft != TriTrue {
		return 'L'
	} else if haveBottom == TriTrue && haveRight == TriTrue && haveTop != TriTrue && haveLeft != TriTrue {
		return 'F'
	} else if haveBottom == TriTrue && haveLeft == TriTrue && haveTop != TriTrue && haveRight != TriTrue {
		return '7'
	} else if haveTop == TriFalse && haveBottom == TriFalse && haveLeft != TriFalse && haveRight != TriFalse {
		return '-'
	} else if haveLeft == TriFalse && haveRight == TriFalse && haveTop != TriFalse && haveBottom != TriFalse {
		return '|'
	} else if haveTop == TriFalse && haveLeft == TriFalse && haveBottom != TriFalse && haveRight != TriFalse {
		return 'F'
	} else if haveTop == TriFalse && haveRight == TriFalse && haveBottom != TriFalse && haveLeft != TriFalse {
		return '7'
	} else if haveBottom == TriFalse && haveRight == TriFalse && haveTop != TriFalse && haveLeft != TriFalse {
		return 'J'
	} else if haveBottom == TriFalse && haveLeft == TriFalse && haveTop != TriFalse && haveRight != TriFalse {
		return 'L'
	} else {
		return rune(0)
		//panic("shouldnt happen")
	}

	return rune(0)
}

func microsecond_print_time(costMatrix map[rune]int, graphData []string) int {
	printTime := 0

	for y := 0; y < len(graphData); y++ {
		for x := 0; x < len(graphData[0]); x++ {
			thisSquare := rune(graphData[y][x])
			val, ok := costMatrix[thisSquare]
			if ok {
				printFactor := 1 + (y) + (1000 * x)
				//fmt.Printf("(%d,%d) this square: %c, matrix: %d, printFactor: %d\n", x, y, thisSquare, val, printFactor)

				//fmt.Printf("about to add %d to printTime=%d\n", val * printFactor, printTime)
				printTime += (val * printFactor)
			}
		}
	}

	return printTime
}

func load_graph_data_from_file(filename string) []string {
	var graphData = make([]string, 0)
	// 1. Open the file
	file, err := os.Open(filename)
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
		graphData = append(graphData, line)
	}

	// 4. Check for errors encountered during scanning
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	return graphData
}

func iteratively_deduce(graphData []string) {
	makingProgress := false
	wantToContinue := true
	iterations := 0
	for wantToContinue {
		iterations++
		makingProgress = false

		for y := 0; y < len(graphData); y++ {
			for x := 0; x < len(graphData[0]); x++ {
				change_to_make := deduce_at_location(graphData, x, y)
				if change_to_make != rune(0) {
					//fmt.Printf("changing location (%d,%d) to value %c\n", x, y, change_to_make)

					runes := []rune(graphData[y])
					runes[x] = change_to_make
					result := string(runes)
					graphData[y] = result

					makingProgress = true
				}
			}
		}

		wantToContinue = makingProgress

		//fmt.Printf("after iteration %d\n", iterations)
		//for _, line := range graphData {
		//fmt.Println(line)
		//}
		//fmt.Println("\n\n")
	}
}

func printGraph(graphData []string) {
	for _, line := range graphData {
		fmt.Println(line)
	}
}

func main() {
	costMatrix := make(map[rune]int)
	costMatrix['|'] = 2
	costMatrix['-'] = 3
	costMatrix['F'] = 5
	costMatrix['7'] = 7
	costMatrix['L'] = 11
	costMatrix['J'] = 13

	var microseconds int

	graphData := load_graph_data_from_file("input")
	iteratively_deduce(graphData)
	microseconds = microsecond_print_time(costMatrix, graphData)
	fmt.Printf("would take %d microseconds to print\n", microseconds)

	toy := load_graph_data_from_file("toy-input")
	iteratively_deduce(toy)
	microseconds = microsecond_print_time(costMatrix, toy)
	fmt.Printf("toy would take %d microseconds to print (we want 290521)\n", microseconds)

	toy_solution := load_graph_data_from_file("toy-solution")
	microseconds = microsecond_print_time(costMatrix, toy_solution)
	fmt.Printf("toy solution would take %d microseconds to print (we want 290521)\n", microseconds)

	tiny := load_graph_data_from_file("tiny-input")
	printGraph(tiny)
	microseconds = microsecond_print_time(costMatrix, tiny)
	fmt.Printf("tiny would take %d microseconds to print (we want 50104)\n", microseconds)

	medium := load_graph_data_from_file("medium-input")
	iteratively_deduce(medium)
	microseconds = microsecond_print_time(costMatrix, medium)
	fmt.Printf("medium would take %d microseconds to print (we want 1853455) \n", microseconds)

	medium_solution := load_graph_data_from_file("medium-solution")
	microseconds = microsecond_print_time(costMatrix, medium_solution)
	fmt.Printf("medium solution, undeduced would take %d microseconds to print (we want 1853455)\n", microseconds)
}
