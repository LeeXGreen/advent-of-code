package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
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

func bfs_to_corner(graph map[string]map[string]bool, start string, corner_nodes []string) []string {
	visited := map[string]bool{start: true}
	queue := []string{start}
	var order []string
	
	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]
		order = append(order, node)

		for _, cornerNode := range corner_nodes {
			if node == cornerNode {
				return order
			}
		}

		for k, _ := range graph[node] {
			if !visited[k] {
				visited[k] = true
				queue = append(queue, k)
			}
		}
	}

	return order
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

	fmt.Printf("%v", connections)

	maxSeen := 0
	maxLight := "0"

	histogram := make(map[int][]string)

	for light, submap := range connections {
		thisCount := len(submap)

		sublist, ok := histogram[thisCount]
		if !ok {
			sublist = make([]string, 0)
		}
		sublist = append(sublist, light)
		histogram[thisCount] = sublist

		if thisCount > maxSeen {
			fmt.Println("new max: ", maxSeen, " for light ", light)
			maxSeen = thisCount
			maxLight = light
		}
	}

	fmt.Println("final max: ", maxSeen, "for light ", maxLight)
	fmt.Printf("%v", histogram)

	potentialCenters := histogram[maxSeen]
	corners := histogram[2]

	maxLength := 0
	maxLight = "0"

	for _, node := range potentialCenters {
		path := bfs_to_corner(connections, node, corners)
		if len(path) > maxLength {
			fmt.Println("new max path length: ", len(path), " for light ", node)
			maxLength = len(path)
			maxLight = node
		}
	}

	fmt.Println("final max: ", maxLength, "for light ", maxLight)
	
}
