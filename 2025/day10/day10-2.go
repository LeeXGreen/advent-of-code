package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

type State struct {
	joltageCounters []int
	numPresses int
}

type Button struct {
	indexes []int
}

type Machine struct {
	desiredState []bool

	desiredJoltageCounters []int

	buttons []Button
}


func parse_line(line string) Machine {
	parsingLightState := false
	parsingButton := false
	parsingButtons := false
	parsingJoltage := false

	machine := Machine{}

	var buttonIndexes []int
	var currentIndex []rune
	var currentJoltage []rune

	for _, c := range line {
		if c == '[' {
			parsingLightState = true
		} else if parsingLightState {
			if c == ']' {
				parsingLightState = false
				parsingButtons = true
			} else if c == '.' {
				machine.desiredState = append(machine.desiredState, false)
			} else if c == '#' {
				machine.desiredState = append(machine.desiredState, true)
			}
		} else if parsingButton {
			if c == ')' {
				parsingButton = false

				theInt, err := strconv.Atoi(string(currentIndex))
				if err != nil {
					fmt.Println("Conversion error", err)
				}
				buttonIndexes = append(buttonIndexes, theInt)

				button := Button{indexes: buttonIndexes}
				machine.buttons = append(machine.buttons, button)

				buttonIndexes = make([]int, 0)
				currentIndex = make([]rune, 0)
			} else if c == ',' {
				theInt, err := strconv.Atoi(string(currentIndex))
				if err != nil {
					fmt.Println("Conversion error", err)
				}
				buttonIndexes = append(buttonIndexes, theInt)
				currentIndex = make([]rune, 0)
			} else {
				currentIndex = append(currentIndex, c)
			}
		} else if parsingButtons {
			if c == '(' {
				parsingButton = true
				buttonIndexes = make([]int, 0)
			} else if c == '{' {
				parsingJoltage = true
				parsingButtons = false
				currentIndex = make([]rune, 0)
			}
		} else if parsingJoltage {
			if c == '}' {
				theInt, err := strconv.Atoi(string(currentJoltage))
				if err != nil {
					fmt.Println("Conversion error", err)
				}
				machine.desiredJoltageCounters = append(machine.desiredJoltageCounters, theInt)

				parsingJoltage = false
			} else if c == ',' {
				theInt, err := strconv.Atoi(string(currentJoltage))
				if err != nil {
					fmt.Println("Conversion error", err)
				}
				machine.desiredJoltageCounters = append(machine.desiredJoltageCounters, theInt)
				currentJoltage = make([]rune, 0)
			} else {
				currentJoltage = append(currentJoltage, c)
			}
		}
	}

	return machine
}

func n_zeroes(n int) []int {
	rv := make([]int, n, n)

	return rv
}

func pressButton(startState State, button Button) State {
	// copy the slice so we don't mutate the parent state's lightState
	currentState := make([]int, len(startState.joltageCounters))
	copy(currentState, startState.joltageCounters)
	for _, index := range button.indexes {
		currentState[index] += 1
	}
	numPresses := startState.numPresses + 1

	return State{joltageCounters: currentState, numPresses: numPresses}
}

// Map applies function f to each element of slice s and returns a new slice.
func Map[T any, U any](s []T, f func(T) U) []U {
	result := make([]U, len(s))
	for i, v := range s {
		result[i] = f(v)
	}
	return result
}

func stringKey(b []int) string {
	items := Map(b, func(i int) string {
		return strconv.Itoa(i)
	})	
	return strings.Join(items, "-")
}

func isInvalid(currentState []int, desiredState []int) bool {
	if len(currentState) != len(desiredState) {
		// weird, but okay
		return true
	}

	for i := 0; i < len(currentState); i++ {
		if currentState[i] > desiredState[i] {
			fmt.Println("returning true in isInvalid")
			return true 
		}
	}

	return false
}

func isEqual(a []int, b []int) bool {
	//fmt.Println("in isEqual: a=", a, "b=", b)
	if len(a) != len(b) {
		// weird, but okay
		//fmt.Println("failing in isEqual")
		return false
	}

	for i := 0; i < len(a); i++ {
		ai := a[i]
		bi := b[i]

		if ai != bi {
			//fmt.Println("failing in isEqual")
			return false
		}
	}

	//fmt.Println("succeeding in isEqual")
	return true
}

func fewestPressesForJoltage(m Machine) int {
	numJoltages := len(m.desiredJoltageCounters)
	if numJoltages == 0 {
		panic("0 joltages is invalid")
	}
	queue := make([]State, 0)
	visited := make(map[string]int, 0)
	
	joltageState := n_zeroes(numJoltages)
	currentState := State{joltageCounters: joltageState, numPresses: 0}
	strk := stringKey(joltageState)
	visited[strk] = 0
	queue = append(queue, currentState)

	for len(queue) > 0 {
		current := queue[0]
		fmt.Println("BFS, len(queue)=", len(queue), "current=", current)
		queue = queue[1:len(queue)]

		Button:
		for _, button := range m.buttons {
			newState := pressButton(current, button)
			if isInvalid(newState.joltageCounters, m.desiredJoltageCounters) {
				// stop iterating
				continue Button
			}
			// if this state is identical to the desired state
			if isEqual(newState.joltageCounters, m.desiredJoltageCounters) {
				// we found it, and we're doing BFS so we are at at the minimum
				return newState.numPresses
			}

			strk = stringKey(newState.joltageCounters)
			val, ok := visited[strk]
			// if newState is not in visited:
			if !ok {
				//     add newState to visited, with value newState.numPresses
				visited[strk] = newState.numPresses
				//	   enqueue newState onto queue
				queue = append(queue, newState)

			// if our number of presses is less than what we already recorded
			} else if val > newState.numPresses {
				visited[strk] = newState.numPresses
				queue = append(queue, newState)
			}
		}

	}

	fmt.Printf("%+v\n\n", visited)
	panic("reached the end, we expect there to be a solution")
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

	sum := 0

	for _, ln := range lines {
		fmt.Println(ln)

		machine := parse_line(ln)
		fmt.Printf("%+v\n", machine)
		fp := fewestPressesForJoltage(machine)
		fmt.Printf("%d presses\n", fp)
		sum += fp

		fmt.Println("\n")
	}

	fmt.Println(sum)
}
