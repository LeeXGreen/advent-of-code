package main

import (
	"bufio"
	"fmt"
	"log"
	"math"
	"os"
	"slices"
	"strings"
	//"strconv"
)

type Side int

const (
	Top Side = iota
	Left
	Bottom
	Right
)

type Coordinate struct {
	X int
	Y int
}

type Room struct {
	Name string

	RecursiveRepresentation []string
	MundaneRepresentation []string

	RecursiveX int
	RecursiveY int

	MundaneX int
	MundaneY int

	// keep track of the number of moves required to move from one opening to another
	MovesTopLeft int
	MovesTopRight int
	MovesTopBottom int
	MovesBottomLeft int
	MovesBottomRight int
	MovesLeftRight int
}

func a_star_on_recursive_representation(graphData []string, start Side, end Side) int {
	//fmt.Println("starting A* algorithm on:")
	//printGraph(graphData)

	startingCoord := recursive_find_doorway(graphData, start)
	endingCoord := recursive_find_doorway(graphData, end)

	//fmt.Println("starting at", startingCoord, "ending at", endingCoord)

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
	fScore[startingCoord] = manhattanDistance(startingCoord, endingCoord)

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
		//fmt.Println("evaluating", coord)
		if coord == endingCoord {
			path := reconstructPath(history, coord)
			//fmt.Printf("%+v", path)
			return len(path) - 1
		}

		openList = slices.Delete(openList, lowestIndex, lowestIndex+1)

		neighbors := getNeighbors(graphData, coord)
		//fmt.Println("neighbors for", coord)
		//fmt.Printf("%+v\n\n", neighbors)

		for _, neighbor := range neighbors {
			costToMove := // no longer just 1
			tentativeGscore := setDefault(gScore, coord, math.Inf(1)) + 1 // always costs 1 instruction to move
			actualNeighborScore := setDefault(gScore, neighbor, math.Inf(1))
			//fmt.Println("evaluating neighbor from", coord, "neighbor=", neighbor, "tentativeGscore=", tentativeGscore, "actualGscore=", actualNeighborScore)
			if tentativeGscore < actualNeighborScore {
				//fmt.Println("found shorter route to", neighbor, "with g score=", tentativeGscore)

				history[neighbor] = coord
				heuristicCost := manhattanDistance(neighbor, endingCoord)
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

	//path := reconstructPath(history, lastCoord)
	//fmt.Printf("%+v", path)
	//panic("got to the end?")

	return 0
}


func output_coords(input Coordinate, roomSize int) Coordinate {
	outputCoord := Coordinate{X: (input.X * roomSize), Y: (input.Y * roomSize)}
    return outputCoord
}

func writeRegion(outputGraph []string, regionToWrite []string, shift Coordinate) {
	fmt.Println("we'd like to write a region that is", len(regionToWrite), "square to shift", shift)

	for sourceY := 0; sourceY < len(regionToWrite[0]); sourceY++ {
		targetY := sourceY + shift.Y

		r := []rune(outputGraph[targetY])
		for sourceX := 0; sourceX < len(regionToWrite[0]); sourceX++ {
			targetX := sourceX + shift.X

			r[targetX] = rune(regionToWrite[sourceY][sourceX])
		}
		s := string(r)
		outputGraph[targetY] = s
	}
}

func recursively_expand(initialRecursiveRoom []string, rooms map[string]Room, expansionFactor int) []string {
	size := len(initialRecursiveRoom) * expansionFactor
	newMap := make([]string, 0, size)
	for y := 0; y < size; y++ {
		newMap = append(newMap, strings.Repeat(" ", size))
	}
	
	for x := 0; x < len(initialRecursiveRoom[0]); x++ {
		for y := 0; y < len(initialRecursiveRoom); y++ {
			recursiveChar := string(initialRecursiveRoom[y][x])
			fmt.Println("expanding: the char found is", recursiveChar)

			iCoord := Coordinate{X: x, Y: y}
			oCoords := output_coords(iCoord, expansionFactor)

			room, ok := rooms[recursiveChar]
			if !ok {
				panic("wtf")
			}

			regionToWrite := room.RecursiveRepresentation
			if len(regionToWrite) == 0 {
				panic("region to write is empty!")
			}

			writeRegion(newMap, room.RecursiveRepresentation, oCoords)
		}
	}

	return newMap
}

func printGraph(graphData []string) {
	for _, line := range graphData {
		fmt.Println(line)
	}
}

func absInt(x int) int {
    if x < 0 {
        return -x
    }
    return x
}

func setDefault[K comparable, V any](m map[K]V, key K, def V) V {
    if val, ok := m[key]; ok {
        return val
    }
    m[key] = def
    return def
}

func manhattanDistance(coordOne Coordinate, coordTwo Coordinate) float64 {
	intVal := absInt(coordTwo.X - coordOne.X) + absInt(coordTwo.Y - coordOne.Y)
	return float64(intVal)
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

func recursive_find_doorway(graphData []string, on Side) *Coordinate {
	switch on {
	case Top:
		y := 0
		for x := 0; x < len(graphData[y]); x++ {
			c := graphData[y][x]

			mundaneRepresentation = rooms[string(c)].MundaneRepresentation
			newCoord := find_doorway(mundaneRepresentation, on)
			if newCoord != nil {
				return newCoord
			}
		}
	case Left:
		x := 0
		for y := 0; y < len(graphData); y++ {
			c := graphData[y][x]

			mundaneRepresentation = rooms[string(c)].MundaneRepresentation
			newCoord := find_doorway(mundaneRepresentation, on)
			if newCoord != nil {
				return newCoord
			}
		}
	case Right:
		x := len(graphData[0]) - 1
		for y := 0; y < len(graphData); y++ {
			c := graphData[y][x]

			mundaneRepresentation = rooms[string(c)].MundaneRepresentation
			newCoord := find_doorway(mundaneRepresentation, on)
			if newCoord != nil {
				return newCoord
			}
		}
	case Bottom:
		y := len(graphData) - 1
		for x := 0; x < len(graphData[y]); x++ {
			c := graphData[y][x]

			mundaneRepresentation = rooms[string(c)].MundaneRepresentation
			newCoord := find_doorway(mundaneRepresentation, on)
			if newCoord != nil {
				return newCoord
			}
		}
	}

	return nil
}

func find_doorway(graphData []string, on Side) *Coordinate {
	switch on {
	case Top:
		y := 0
		for x := 0; x < len(graphData[y]); x++ {
			c := graphData[y][x]
			if c == '.' {
				newCoord := Coordinate{X: x, Y: y}
				return &newCoord
			}
		}
	case Left:
		x := 0
		for y := 0; y < len(graphData); y++ {
			c := graphData[y][x]
			if c == '.' {
				newCoord := Coordinate{X: x, Y: y}
				return &newCoord
			}
		}
	case Right:
		x := len(graphData[0]) - 1
		for y := 0; y < len(graphData); y++ {
			c := graphData[y][x]
			if c == '.' {
				newCoord := Coordinate{X: x, Y: y}
				return &newCoord
			}
		}
	case Bottom:
		y := len(graphData) - 1
		for x := 0; x < len(graphData[y]); x++ {
			c := graphData[y][x]
			if c == '.' {
				newCoord := Coordinate{X: x, Y: y}
				return &newCoord
			}
		}
	}

	panic("invalid side")
}

func a_star(graphData []string, start Side, end Side) int {
	//fmt.Println("starting A* algorithm on:")
	//printGraph(graphData)

	startingCoord := find_doorway(graphData, start)
	endingCoord := find_doorway(graphData, end)

	//fmt.Println("starting at", startingCoord, "ending at", endingCoord)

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
	fScore[startingCoord] = manhattanDistance(startingCoord, endingCoord)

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
		//fmt.Println("evaluating", coord)
		if coord == endingCoord {
			path := reconstructPath(history, coord)
			//fmt.Printf("%+v", path)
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
				heuristicCost := manhattanDistance(neighbor, endingCoord)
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

	//path := reconstructPath(history, lastCoord)
	//fmt.Printf("%+v", path)
	//panic("got to the end?")

	return 0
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

	rooms := make(map[string]Room, 0)

	var add_room = func(name string, recursive []string, mundane []string) {
		if strings.TrimSpace(name) != "" {
			recursiveX := len(recursive[0])
			recursiveY := len(recursive)
			mundaneX := len(mundane[0])
			mundaneY := len(mundane)

			r := Room{ Name: name, RecursiveRepresentation: recursive, MundaneRepresentation: mundane}

			r.RecursiveX = recursiveX
			r.RecursiveY = recursiveY
			r.MundaneX = mundaneX
			r.MundaneY = mundaneY

			r.MovesTopLeft = a_star(r.MundaneRepresentation, Top, Left)
			r.MovesTopRight = a_star(r.MundaneRepresentation, Top, Right)
			r.MovesTopBottom = a_star(r.MundaneRepresentation, Top, Bottom)
			r.MovesBottomLeft = a_star(r.MundaneRepresentation, Bottom, Left)
			r.MovesBottomRight = a_star(r.MundaneRepresentation, Bottom, Right)
			r.MovesLeftRight = a_star(r.MundaneRepresentation, Left, Right)

			rooms[name] = r
		}
	}

	var currentName string
	var recursiveLines []string
	var mundaneLines []string

	var inRecursive bool
	var inMundane bool
	var inName bool

	var resetVariables = func() {
		recursiveLines = make([]string, 0)
		mundaneLines = make([]string, 0)
		inName = true
		inRecursive = false
		inMundane = false
	}

	// 3. Loop through each line
	for scanner.Scan() {
		line := scanner.Text() // Get the line as a string (newline stripped)
		//fmt.Println("working on", line)
		if strings.TrimSpace(line) == "" {
			//fmt.Println("line is blank, changing modes from:", inName, inRecursive, inMundane)
			// move from room name to recursive, recursive to mundane
			if inName {
				inRecursive = true
				inName = false
			} else if inRecursive {
				inMundane = true
				inRecursive = false
			}
			//fmt.Println("to:", inName, inRecursive, inMundane)
		} else if strings.HasPrefix(line, "Room ") {
			//fmt.Println("in name line")

			captureNext := false

			for _, c := range line {
				if captureNext {
					add_room(currentName, recursiveLines, mundaneLines)
					currentName = string(c)
					resetVariables()
					break
				}
				if c == '"' {
					captureNext = true
				}
			}
		} else if inRecursive {
			//fmt.Println("adding to recursive")
			recursiveLines = append(recursiveLines, line)
		} else if inMundane {
			//fmt.Println("adding to mundane")
			mundaneLines = append(mundaneLines, line)
		}
	}

	// 4. Check for errors encountered during scanning
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	add_room(currentName, recursiveLines, mundaneLines)

	//fmt.Printf("%+v", rooms)

	for name, room := range rooms {
		fmt.Println("Room ", name)
		fmt.Println("Mundane Representation:")
		printGraph(room.MundaneRepresentation)

		fmt.Println("Moves Top <-> Left", room.MovesTopLeft)
		fmt.Println("Moves Top <-> Right", room.MovesTopRight)
		fmt.Println("Moves Top <-> Bottom", room.MovesTopBottom)
		fmt.Println("Moves Bottom <-> Left", room.MovesBottomLeft)
		fmt.Println("Moves Bottom <-> Right", room.MovesBottomRight)
		fmt.Println("Moves Left <-> Right", room.MovesLeftRight)
	}

	output := rooms["T"].RecursiveRepresentation
	expansionFactor := len(output)
	for i := 0; i < 8; i++ {
		output = recursively_expand(output, rooms, expansionFactor)

		fmt.Println("we have expanded", i+1, "times")
		for _, line := range output {
			fmt.Println(line)
		}
	}
	//output = mundanify_expanded_graph(output)

	//for _, line := range output {
		//fmt.Println(line)
	//}
}