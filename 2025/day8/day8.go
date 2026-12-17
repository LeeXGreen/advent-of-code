package main

import (
	"bufio"
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"os"
	"slices"
	"strconv"
	"strings"
)

type Coordinate struct {
	x float64
	y float64
	z float64
}

type Point struct {
	x int
	y int
	z int
}

type Pair struct {
	one Point
	two Point

	distance float64
	connected bool
}

func makePoints(lines []string) []Point {
 	points := make([]Point, 0, len(lines))
	for _, line := range lines {
		parts := strings.Split(line, ",")

		if len(parts) > 2 {
			xStr := parts[0]
			x, err := strconv.Atoi(xStr)
			if err != nil {
				fmt.Println("Conversion error:", err)
			}

			yStr := parts[1]
			y, err := strconv.Atoi(yStr)
			if err != nil {
				fmt.Println("Conversion error:", err)
			}

			zStr := parts[2]
			z, err := strconv.Atoi(zStr)
			if err != nil {
				fmt.Println("Conversion error:", err)
			}

			points = append(points, Point{x: x, y: y, z: z})
		}
	}

	return points
}

/*

A linear expected time randomized algorithm of Rabin (1976), modified slightly by Richard Lipton to make its analysis easier,
proceeds as follows, on an input set S consisting of n points in a k -dimensional Euclidean space:

1. Select n pairs of points uniformly at random, with replacement, and let d be the minimum distance of the selected pairs.
2. Round the input points to a square grid of points whose size (the separation between adjacent grid points) is d,
   and use a hash table to collect together pairs of input points that round to the same grid point.
3. For each input point, compute the distance to all other inputs that either round to the same grid point or to another grid point
   within the Moore neighborhood of 3^k − 1 surrounding grid points.
4. Return the smallest of the distances computed throughout this process.

The algorithm will always correctly determine the closest pair, because it maps any pair closer than distance d to the same
grid point or to adjacent grid points. The uniform sampling of pairs in the first step of the algorithm (compared to a
different method of Rabin for sampling a similar number of pairs) simplifies the proof that the expected number of distances
computed by the algorithm is linear.

*/
func closestTwoPointsNotYetConnected(points []Point, fastConnections map[Point][]Point) Pair {
	//1. Select n pairs of points uniformly at random, with replacement, and let d be the minimum distance of the selected pairs.
    size := len(points)
	pairs := nRandomPairs(points, size)
	//fmt.Println("selected", size, "random pairs:", pairs)
	minDistance := setDistanceReturnMinimum(pairs)
	//fmt.Println("min distance among these pairs was", minDistance)

	//2. Round the input points to a square grid of points whose size (the separation between adjacent grid points) is d,
    //   and use a hash table to collect together pairs of input points that round to the same grid point.
	rounded := roundPoints(points, minDistance)

	ht := make(map[Coordinate][]Point, 0)
	for i, point := range points {
		roundedPoint := rounded[i]
		existingPoints := ht[roundedPoint]
		existingPoints = append(existingPoints, point)
		ht[roundedPoint] = existingPoints
	}

	//3. For each input point, compute the distance to all other inputs that either round to the same grid point or to another grid point
    //   within the Moore neighborhood of 3^k − 1 surrounding grid points.
	minSeen := math.Inf(1)
	var minPair Pair

	for i, inputPoint := range points {
		toCalculate := make([]Coordinate, 0)

		roundedPoint := rounded[i]
		toCalculate = append(toCalculate, roundedPoint)

		neighbors := gridNeighbors(roundedPoint, minDistance)
		for _, neighbor := range neighbors {
			toCalculate = append(toCalculate, neighbor)
		}

		for _, roundedPointToCalculate := range toCalculate {
			realPoints := ht[roundedPointToCalculate]
			RealPoint:
			for _, rp := range realPoints {
				if inputPoint == rp {
					continue RealPoint
				}

				for _, linkedPoint := range fastConnections[inputPoint] {
					if linkedPoint == rp {
						continue RealPoint
					}
				}

				distance := inputPoint.distanceTo(rp)
				if distance < minSeen {
					minSeen = distance
					minPair = Pair{one: inputPoint, two: rp, distance: distance}
				}
			}
		}
	}

	return minPair
}

func roundPoints(points []Point, gridSize float64) []Coordinate {
	roundedPoints := make([]Coordinate, len(points))
	for _, point := range points {
		// for each point, round its x, y, and z values to the closest multiple of gridSize
		newX := roundToGridSize(point.x, gridSize)
		newY := roundToGridSize(point.y, gridSize)
		newZ := roundToGridSize(point.z, gridSize)

		outputPoint := Coordinate{x: newX, y: newY, z: newZ}
		roundedPoints = append(roundedPoints, outputPoint)
	}

	return roundedPoints
}

func roundToGridSize(value int, gridSize float64) float64 {
	ratio := float64(value) / gridSize
	integerPart, fractionalPart := math.Modf(ratio)
	if fractionalPart > 0.5 {
		return (integerPart+1) * gridSize
	} else {
		return (integerPart) * gridSize
	}
}

func gridNeighbors(coordinate Coordinate, gridSize float64) []Coordinate {
	neighbors := make([]Coordinate, 26)	

	leftX := coordinate.x - gridSize
	rightX := coordinate.x + gridSize
	topY := coordinate.y + gridSize
	bottomY := coordinate.y - gridSize

	xVals := []float64{leftX, coordinate.x, rightX}
	yVals := []float64{topY, coordinate.y, bottomY}

	// nine above us
	aboveZ := coordinate.z + gridSize
	for _, x := range xVals {
		for _, y := range yVals {
			thisCoordinate := Coordinate{x: x, y: y, z: aboveZ}
			neighbors = append(neighbors, thisCoordinate)
		}
	}
	// eight on our level
	for _, x := range xVals {
		for _, y := range yVals {
			if x != coordinate.x || y != coordinate.y {
				thisCoordinate := Coordinate{x: x, y: y, z: coordinate.z}
				neighbors = append(neighbors, thisCoordinate)
			}
		}
	}

	// nine below us
	belowZ := coordinate.z - gridSize
	for _, x := range xVals {
		for _, y := range yVals {
			thisCoordinate := Coordinate{x: x, y: y, z: belowZ}
			neighbors = append(neighbors, thisCoordinate)
		}
	}

	return neighbors
}

func nRandomPairs(points []Point, n int) []Pair {
	pairs := make([]Pair, 0, n)

	for i := 0; i < n; i++ {
		randomIndex := rand.IntN(len(points))
		secondRandomIndex := rand.IntN(len(points)-1)

		if secondRandomIndex >= randomIndex {
			// bump it up by one to avoid collision
			secondRandomIndex++
		}

		pair := Pair{one: points[randomIndex], two: points[secondRandomIndex]}
		pairs = append(pairs, pair)
	}

	return pairs
}

func setDistanceReturnMinimum(pairs []Pair) float64 {
	minSeen := math.Inf(1)

	for _, pair := range pairs {
		d := pair.one.distanceTo(pair.two)
		pair.distance = d
		if d < minSeen {
			minSeen = d
		}
	}

	return minSeen
}

func (p Point) distanceTo(other Point) float64 {
	xDiff := p.x - other.x
	yDiff := p.y - other.y
	zDiff := p.z - other.z

	distSq := float64(xDiff * xDiff + yDiff * yDiff + zDiff * zDiff)
	return math.Sqrt(distSq)
}

func findExistingCircuit(point Point, existingCircuits [][]Point) int {
	for i, c := range existingCircuits {
		for _, pt := range c {
			if pt == point {
				return i
			}
		}
	}

	return -1
}

func findCircuits(existingConnections []Pair, points []Point) map[int]int {
	//fmt.Println("attempting to find circuits with", len(existingConnections) / 2, "connections")

	histogram := make(map[int]int, 0)
	circuits := make([][]Point, 0)

	// each connection either forms a new circuit, or adds to an existing circuit
	for i := 0; i < len(existingConnections); i += 2 {
		ec := existingConnections[i]
		fmt.Println("examining", ec)

		ecOneIndex := findExistingCircuit(ec.one, circuits)
		ecTwoIndex := findExistingCircuit(ec.two, circuits)

		//fmt.Println("indexes:", ecOneIndex, ecTwoIndex)

		if ecOneIndex == ecTwoIndex && ecOneIndex >= 0 {
			// this is just the reversed version of a connection we already have
			fmt.Println("skipping because both are already in", ecOneIndex)
		} else if ecOneIndex == -1 && ecTwoIndex == -1 {
			// new circuit
			fmt.Println("creating new circuit from", ec)

			points := []Point{ec.one, ec.two}
			circuits = append(circuits, points)
		} else if ecOneIndex != ecTwoIndex && ecOneIndex >= 0 && ecTwoIndex >= 0 {
			// both exist, merge
			winner := min(ecOneIndex, ecTwoIndex)
			loser := max(ecOneIndex, ecTwoIndex)

			fmt.Println("found two existing circuits", ecOneIndex, ecTwoIndex, "winner is", winner, "loser is", loser)

			loserCircuit := circuits[loser]
			circuits := slices.Delete(circuits, loser, loser+1)

			fmt.Println("after delete:", circuits)

			for _, pt := range loserCircuit {
				fmt.Println("adding", pt, "to circuit at index", winner)
				circuits[winner] = append(circuits[winner], pt)
			}
		} else if ecOneIndex >= 0 && ecTwoIndex == -1 {
			fmt.Println("adding", ec.two, "to circuit with index", ecOneIndex)
			// add to existing circuit
			circuits[ecOneIndex] = append(circuits[ecOneIndex], ec.two)
		} else if ecOneIndex == -1 && ecTwoIndex >= 0 {
			// add to existing circuit
			fmt.Println("adding", ec.one, "to circuit with index", ecTwoIndex)
			circuits[ecTwoIndex] = append(circuits[ecTwoIndex], ec.one)
		}
	
		fmt.Println("after this round:", circuits)
		fmt.Println("\n")
	}

	fmt.Println("after all reconstruction:", circuits)

	for _, c := range circuits {
		size := len(c)
		histogram[size]++
	}

	// find every point not represented in a circuit -- it's a single-node circuit
	for _, pt := range points {
		foundPoint := false

		PointInCircuit:
		for _, c := range circuits {
			for _, cpt := range c {
				if pt == cpt {
					foundPoint = true
					break PointInCircuit
				}
			}
		}

		if !foundPoint {
			histogram[1]++
		}
	}

	return histogram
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

	points := makePoints(lines)
	existingConnections := make([]Pair, 0)

	fastConnections := make(map[Point][]Point, 0)

	for i := 0; i < 1000; i++ {
		pairOfPoints := closestTwoPointsNotYetConnected(points, fastConnections)
		fmt.Println("closest two points:", pairOfPoints.one, pairOfPoints.two)

		pairOfPoints.connected = true
		existingConnections = append(existingConnections, pairOfPoints)
		prevPoints := fastConnections[pairOfPoints.one]
		prevPoints = append(prevPoints, pairOfPoints.two)
		fastConnections[pairOfPoints.one] = prevPoints

		reversePair := Pair{one: pairOfPoints.two, two: pairOfPoints.one, connected: true, distance: pairOfPoints.distance}
		existingConnections = append(existingConnections, reversePair)
		prevPoints = fastConnections[pairOfPoints.two]
		prevPoints = append(prevPoints, pairOfPoints.one)
		fastConnections[pairOfPoints.two] = prevPoints

		circuits := findCircuits(existingConnections, points)
		fmt.Println(circuits)
		fmt.Println("\n")
	}

	fmt.Println("existing connections:", existingConnections)
}
