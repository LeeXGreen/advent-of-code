package main

import (
	"bufio"
	"fmt"
	"log"
	"math"
	"os"
	"slices"
)

type Coordinate struct {
	X int
	Y int
}

func absInt(x int) int {
    if x < 0 {
        return -x
    }
    return x
}


func load_regions_from_file(filename string) [][]string {
	var regions = make([][]string, 0)
	regionIndex := 0
	regions = append(regions, make([]string, 0))

	// 1. Open the file
	file, err := os.Open(filename)
	if err != nil {
		log.Fatal(err)
	}
	// Ensure the file closes when the function exits
	defer file.Close()

	// 2. Create a new Scanner
	scanner := bufio.NewScanner(file)

	needToInit := false
	// 3. Loop through each line
	for scanner.Scan() {
		line := scanner.Text() // Get the line as a string (newline stripped)

		if line == "" {
			// start a new region when we next hit a real line
			needToInit = true
			continue
		} else if needToInit {
			regions = append(regions, make([]string, 0))
			regionIndex++

			needToInit = false
		}

		regions[regionIndex] = append(regions[regionIndex], line)
	}

	// 4. Check for errors encountered during scanning
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	return regions
}

func printGraph(graphData []string) {
	for _, line := range graphData {
		fmt.Println(line)
	}
}

func find_object(graphData []string, objectName string, objectRepresentation rune) Coordinate {
	for y := 0; y < len(graphData); y++ {
		for x := 0; x < len(graphData[y]); x++ {
			char := graphData[y][x]
			if rune(char) == objectRepresentation {
				coord := Coordinate{X: x, Y: y}
				return coord
			}
		}
	}

	errMsg := fmt.Sprintf("no %s in this region!", objectName)
	panic(errMsg)
}

func find_destination(graphData []string) Coordinate {
	return find_object(graphData, "shelter", 'S')
}
func find_robot(graphData []string) Coordinate {
	return find_object(graphData, "robot", '@')
}

func getNeighbors(graphData []string, coord Coordinate) []Coordinate {
	coords := make([]Coordinate, 0)

	if coord.Y > 0 {
		topNeighbor := graphData[coord.Y-1][coord.X]
		if topNeighbor == '.' || topNeighbor == 'S' {
			topCoord := Coordinate{X:coord.X, Y:coord.Y-1}
			coords = append(coords, topCoord)
		}
	}
	if coord.Y < len(graphData) - 1 {
		bottomNeighbor := graphData[coord.Y+1][coord.X]
		if bottomNeighbor == '.' || bottomNeighbor == 'S' {
			bottomCoord := Coordinate{X:coord.X, Y:coord.Y+1}
			coords = append(coords, bottomCoord)
		}
	}

	if coord.X > 0 {
		leftNeighbor := graphData[coord.Y][coord.X-1]
		if leftNeighbor == '.' || leftNeighbor == 'S' {
			leftCoord := Coordinate{X:coord.X-1, Y:coord.Y}
			coords = append(coords, leftCoord)
		}
	}
	if coord.X < len(graphData) - 1 {
		rightNeighbor := graphData[coord.Y][coord.X+1]
		if rightNeighbor == '.' || rightNeighbor == 'S' {
			rightCoord := Coordinate{X:coord.X+1, Y:coord.Y}
			coords = append(coords, rightCoord)
		}
	}

	return coords
}

func manhattanDistance(coordOne Coordinate, coordTwo Coordinate) float64 {
	intVal := absInt(coordTwo.X - coordOne.X) + absInt(coordTwo.Y - coordOne.Y)
	return float64(intVal)
}

func setDefault[K comparable, V any](m map[K]V, key K, def V) V {
    if val, ok := m[key]; ok {
        return val
    }
    m[key] = def
    return def
}

func reconstructPath(history map[Coordinate]Coordinate, current Coordinate) []Coordinate {
	//fmt.Printf("attempting to reconstruct path starting backwards from %+v\n\n", current)
	//fmt.Printf("history is: %+v", history)
	path := []Coordinate{current}
	ok := true
	for ok {
		//fmt.Println("attempting to fetch history for", current)
		val, ok := history[current]
		if !ok {
			//fmt.Println("history not found for", current)
			return path
		}
		current = val

		path = slices.Insert(path, 0, current)
	}

	return path
}

func a_star(graphData []string, startingCoord Coordinate) int {
	fmt.Println("starting A* algorithm on:")
	printGraph(graphData)

	shelterCoords := find_destination(graphData)
	fmt.Println("starting at", startingCoord, "ending at", shelterCoords)

	// to be evaluated
	openList := []Coordinate{startingCoord}

	// parent points to child
	history := make(map[Coordinate]Coordinate)

	// currently known cost of the cheapest path from start to this coord
	gScore := make(map[Coordinate]float64, 0)
	gScore[startingCoord] = 0

	// f[n] = g[n] + h[n]
	// fScore is our current best guess as to how cheap a path could be from start to finish
	// if it goes through n.
	fScore := make(map[Coordinate]float64, 0)
	fScore[startingCoord] = manhattanDistance(startingCoord, shelterCoords)

	var lastCoord Coordinate

	for len(openList) > 0 {
		lowestFscore := setDefault(fScore, openList[0], math.Inf(1))
		lowestIndex := 0

		// find the lowest f score
		for i, coord := range openList {
			if setDefault(fScore, coord, math.Inf(1)) < lowestFscore {
				lowestFscore = fScore[coord]
				lowestIndex = i
			}
		}

		coord := openList[lowestIndex]
		lastCoord = coord
		//fmt.Println("evaluating", coord)
		if coord == shelterCoords {
			path := reconstructPath(history, coord)
			fmt.Printf("%+v", path)
			return len(path) - 1
		}

		openList = slices.Delete(openList, lowestIndex, lowestIndex+1)

		neighbors := getNeighbors(graphData, coord)
		//fmt.Println("neighbors for", coord)
		//fmt.Printf("%+v\n\n", neighbors)

		for _, neighbor := range neighbors {
			tentativeGscore := setDefault(gScore, coord, math.Inf(1)) + 1 // always costs 1 instruction to move
			actualNeighborScore := setDefault(gScore, neighbor, math.Inf(1))
			//fmt.Println("evaluating neighbor from", coord, "neighbor=", neighbor, "tentativeGscore=", tentativeGscore, "actualGscore=", actualNeighborScore)
			if tentativeGscore < actualNeighborScore {
				//fmt.Println("found shorter route to", neighbor, "with g score=", tentativeGscore)

				history[neighbor] = coord
				heuristicCost := manhattanDistance(neighbor, shelterCoords)
				gScore[neighbor] = tentativeGscore
				fScore[neighbor] = tentativeGscore + heuristicCost

				if !slices.Contains(openList, neighbor) {
					//fmt.Println("adding to open list:", neighbor)
					openList = append(openList, neighbor)
				}
			} else {
				//fmt.Println("no shorter route: ", tentativeGscore, actualNeighborScore)
			}
		}
	}

	path := reconstructPath(history, lastCoord)
	fmt.Printf("%+v", path)
	panic("got to the end?")
}

func is_vertical_line_of_crystals(graphData []string, x int) bool {
	//printGraph(graphData)
	//fmt.Println("attempting to find a line at x=", x)

	var line string
	var r rune

	for y := 0; y < len(graphData); y++ {
		line = graphData[y]
		//fmt.Println("attempting to index into", line)
		r = rune(line[x])

		if r != '#' {
			//fmt.Println("no line at", x)
			return false
		}
	}

	//fmt.Println("line at", x)
	return true
}

func write_region(outputRegions [][]string, graphData []string, leftSide int, rightSide int) [][]string {
	regionIndex := len(outputRegions)
	outputRegions = append(outputRegions, make([]string, len(graphData), len(graphData)))

	for y := 0; y < len(graphData); y++ {
		runes := make([]rune, 0, rightSide + 1 - leftSide)
		for x := leftSide; x < rightSide + 1; x++ {
			runes = append(runes, rune(graphData[y][x]))
		}
		outputRegions[regionIndex][y] = string(runes)
	}

	return outputRegions
}

func split_into_vertical_regions(graphData []string) [][]string {
	outputRegions := make([][]string, 0)
	leftSide := 0

	for x := 1; x < len(graphData[0]); x++ {
		// walk across, looking for vertical lines
		if is_vertical_line_of_crystals(graphData, x) {
			// when we hit one, write out the whole region we just moved across,
			// counting the line we just found
			outputRegions = write_region(outputRegions, graphData, leftSide, x)

			// set the new left side to this line of crystals
			leftSide = x
		}
	}

	return outputRegions
}

func main() {
	regions := load_regions_from_file("input")
	product := 1

	var i int
	var region []string
	for i, region = range regions {
		sum := 0
		//printGraph(region)
		verticalRegions := split_into_vertical_regions(region)
		fmt.Println("split into", len(verticalRegions), "vertical regions")
		for i, vr := range verticalRegions {
			// find each robot and work it individually (they shouldn't interact :fingers_crossed:)
			coords := find_robot(graphData)
			numMovesThisRegion := a_star(graphData, coords)

			sum += numMovesThisRegion
			fmt.Println("vertical region ", i, "took", numMovesThisRegion, "moves. new sum is", sum)
		}
		product *= sum
		fmt.Println("region ", i, "took", sum, "moves. new product is", product)
	}
}
