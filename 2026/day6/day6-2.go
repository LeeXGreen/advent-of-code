package main

import (
	"bufio"
	"fmt"
	"log"
	"maps"
	"os"
	"slices"
	"strings"
)

// Map applies function f to each element of slice s and returns a new slice.
func Map[T any, U any](s []T, f func(T) U) []U {
	result := make([]U, len(s))
	for i, v := range s {
		result[i] = f(v)
	}
	return result
}

func gather_neighbors(grid [][]string, x int, y int) []string {
	rv := make([]string, 0)

	if y > 0 {
		up := y - 1
		neighbor := grid[up][x]

		fmt.Println("attempting to find upper neighbor at x=", x, ", y=", up, "found ", neighbor)

		if neighbor != "" {
			rv = append(rv, neighbor)
		}
	}

	if x > 0 {
		left := x - 1
		neighbor := grid[y][left]

		fmt.Println("attempting to find left neighbor at x=", left, ", y=", y, "found ", neighbor)

		if neighbor != "" {
			rv = append(rv, neighbor)
		}
	}

	if x < len(grid)-1 {
		right := x + 1
		neighbor := grid[y][right]

		fmt.Println("attempting to find right neighbor at x=", right, ", y=", y, "found ", neighbor)

		if neighbor != "" {
			rv = append(rv, neighbor)
		}
	}

	if y < len(grid)-1 {
		down := y + 1
		neighbor := grid[down][x]

		fmt.Println("attempting to find right neighbor at x=", x, ", y=", down, "found ", neighbor)

		if neighbor != "" {
			rv = append(rv, neighbor)
		}
	}

	fmt.Println("found neighbors: ", rv)
	return rv
}

func intersect[T comparable](a, b []T) []T {
	set := make(map[T]struct{}, len(a))
	for _, v := range a {
		set[v] = struct{}{}
	}

	var result []T
	for _, v := range b {
		if _, ok := set[v]; ok {
			result = append(result, v)
			// Remove from map to ensure unique elements in result
			delete(set, v)
		}
	}
	return result
}

func removeAlreadyPlaced(potentialPlacements []string, alreadyPlaced map[string]bool) []string {
	out := make([]string, 0)
	for _, element := range potentialPlacements {
		_, exists := alreadyPlaced[element]
		if !exists {
			out = append(out, element)
		} else {
			fmt.Println(element, "already placed")
		}
	}
	return out
}

func map_to_grid(size int, graph map[string]map[string]bool, histogram map[int]map[string]bool, upper_left_node string) [][]string {
	alreadyPlaced := make(map[string]bool)

	grid := make([][]string, size, size)
	for i, _ := range grid {
		grid[i] = make([]string, size, size)
	}

	grid[0][0] = upper_left_node
	alreadyPlaced[upper_left_node] = true

	for x := 0; x < size; x++ {
		for y := 0; y < size; y++ {
			alreadySet := grid[y][x]
			if alreadySet != "" {
				fmt.Println("skipping x=", x, ", y=", y)
				continue
			}

			existingNeighbors := gather_neighbors(grid, x, y)

			if len(existingNeighbors) < 1 {
				panic("need neighbors to solve!")
			}

			firstNeighbor := existingNeighbors[0]
			potentialPlacements := make([]string, 0)
			for connection, _ := range graph[firstNeighbor] {
				potentialPlacements = append(potentialPlacements, connection)
			}

			fmt.Println("initial set of potential placements: ", potentialPlacements)

			for _, neighbor := range existingNeighbors {
				connections := slices.Collect(maps.Keys(graph[neighbor]))
				potentialPlacements = intersect(potentialPlacements, connections)

				fmt.Println("connections for", neighbor, ": ", connections)
				fmt.Println("potential placements after intersection:", potentialPlacements)
			}

			potentialPlacements = removeAlreadyPlaced(potentialPlacements, alreadyPlaced)

			fmt.Println("potential placements after deletion: ", potentialPlacements,
				"len=", len(potentialPlacements))

			matchingPlacements := make([]string, 0)
			desiredNumberOfNeighbors := 4
			if ((x == 0) && (y == 0)) || ((x == size-1) && (y == 0)) || ((x == 0) && (y == size-1)) || ((x == size-1) && (y == size-1)) {
				desiredNumberOfNeighbors = 2
			} else if (x == 0) || (y == 0) || (x == size-1) || (y == size-1) {
				desiredNumberOfNeighbors = 3
			}

			for _, placement := range potentialPlacements {
				desiredMap := histogram[desiredNumberOfNeighbors]
				_, ok := desiredMap[placement]
				if ok {
					matchingPlacements = append(matchingPlacements, placement)
				}
			}

			fmt.Println("potential placements after matching:", matchingPlacements,
				"len=", len(matchingPlacements))

			if len(matchingPlacements) < 1 {
				panic("no solve possible!")
			}

			// choose the highest (?) numbered node, for consistency
			slices.Sort(matchingPlacements)

			chosen := matchingPlacements[0]
			if chosen == "" {
				panic("refusing to place empty string!")
			}
			grid[y][x] = chosen
			alreadyPlaced[chosen] = true
			fmt.Println("placed ", chosen, " at x=", x, " y=", y)
		}
	}

	return grid
}

type Pair struct {
	X int
	Y int
}

func find_in_grid(grid [][]string, value string) Pair {
	for x := 0; x < len(grid[0]); x++ {
		for y := 0; y < len(grid); y++ {
			if grid[y][x] == value {
				pair := Pair{X: x, Y: y}
				return pair
			}
		}
	}

	panic("couldnt find it in the grid, boss")
	return Pair{}
}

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

	connections := make(map[string]map[string]bool)

	// 3. Loop through each line
	for scanner.Scan() {
		line := scanner.Text() // Get the line as a string (newline stripped)

		parts := strings.Split(line, "-")
		light := parts[0]
		children := strings.Split(parts[1], ",")
		for _, child := range children {
			submap, ok := connections[light]
			if !ok {
				submap = make(map[string]bool)
				connections[light] = submap
			}
			connections[light][child] = true

			submap, ok = connections[child]
			if !ok {
				submap = make(map[string]bool)
				connections[child] = submap
			}
			connections[child][light] = true
		}
	}

	// 4. Check for errors encountered during scanning
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	//fmt.Printf("%v", connections)
	fmt.Printf("len connections is %d", len(connections))

	maxSeen := 0
	maxLight := "0"

	histogram := make(map[int]map[string]bool)

	for light, submap := range connections {
		thisCount := len(submap)

		submap, ok := histogram[thisCount]
		if !ok {
			submap = make(map[string]bool)
			histogram[thisCount] = submap
		}
		submap[light] = true

		if thisCount > maxSeen {
			//fmt.Println("new max: ", maxSeen, " for light ", light)
			maxSeen = thisCount
			maxLight = light
		}
	}

	fmt.Println("final max: ", maxSeen, "for light ", maxLight)
	fmt.Printf("%v", histogram)

	corners := slices.Collect(maps.Keys(histogram[2]))
	smallestCorner := corners[0]
	for _, cornerNode := range corners {
		if cornerNode < smallestCorner {
			smallestCorner = cornerNode
		}
	}

	// 1681 nodes in the input, sqrt(1681) == 41
	initialRepresentation := map_to_grid(41, connections, histogram, smallestCorner)
	fmt.Printf("%v", initialRepresentation)

	// generate every flipped / rotated version and attempt to map them to the following constraints:
	// LOL. we got lucky and the version we generated matches the constraints.

	pair1 := find_in_grid(initialRepresentation, "1")
	pair2 := find_in_grid(initialRepresentation, "2")
	pair3 := find_in_grid(initialRepresentation, "3")

	fmt.Println("light 1 is at", pair1, "in this grid")
	fmt.Println("light 2 is at", pair2, "in this grid")
	fmt.Println("light 3 is at", pair3, "in this grid")

	// The light with ID 1 goes at coordinates 47,30.
	// The light with ID 2 goes at coordinates 29,59.
	// The light with ID 3 goes at coordinates 56,35.

	desired_1_to_2_vector := Pair{X: 29 - 47, Y: 59 - 30}
	desired_2_to_3_vector := Pair{X: 56 - 29, Y: 35 - 59}
	desired_3_to_1_vector := Pair{X: 47 - 56, Y: 30 - 35}

	actual_1_to_2_vector := Pair{X: pair2.X - pair1.X, Y: pair2.Y - pair1.Y}
	actual_2_to_3_vector := Pair{X: pair3.X - pair2.X, Y: pair3.Y - pair2.Y}
	actual_3_to_1_vector := Pair{X: pair1.X - pair3.X, Y: pair1.Y - pair3.Y}

	fmt.Println("desired 1 to 2 is", desired_1_to_2_vector, "actual is", actual_1_to_2_vector)
	fmt.Println("desired 2 to 3 is", desired_2_to_3_vector, "actual is", actual_2_to_3_vector)
	fmt.Println("desired 3 to 1 is", desired_3_to_1_vector, "actual is", actual_3_to_1_vector)

	if (desired_1_to_2_vector == actual_1_to_2_vector) && (desired_2_to_3_vector == actual_2_to_3_vector) && (desired_3_to_1_vector == actual_3_to_1_vector) {
		// this is the right coordinate system,
		// so we just need to find 2026 and shift it to the specified coordinates.
		shiftX := 47 - pair1.X
		shiftY := 30 - pair1.Y

		pair2026 := find_in_grid(initialRepresentation, "2026")

		finalCoordinates := Pair{X: pair2026.X + shiftX, Y: pair2026.Y + shiftY}
		fmt.Println("final 2026 coordinates are", finalCoordinates)

	}

}
