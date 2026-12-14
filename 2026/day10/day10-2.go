package main

// Implemented using Claude Code and a local Qwen3.8 model
// part 1 solved without LLMs! :)

import (
	"bufio"
	"container/heap"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"
)

type Coordinate struct {
	X int
	Y int
}

// load_regions_from_file reads the puzzle input and returns one slice of lines
// per region (regions are separated by blank lines). Reused from part 1.
func load_regions_from_file(filename string) [][]string {
	regions := append(make([][]string, 0), make([]string, 0))
	regionIndex := 0

	file, err := os.Open(filename)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	needToInit := false
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			needToInit = true
			continue
		}
		if needToInit {
			regions = append(regions, make([]string, 0))
			regionIndex++
			needToInit = false
		}
		regions[regionIndex] = append(regions[regionIndex], line)
	}
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
	return regions
}

// Region holds everything the solver needs for one region: the walkable-cell
// index, the per-cell transition table, shelter flags, robot start cells, and
// the single-robot distance-to-shelter table used by the heuristic.
type Region struct {
	grid       []string
	cellCoords []Coordinate // cell index -> coordinate
	numCells   int
	robots     []int // cell index of each robot's start
	isShelter  []bool // cell index -> is a shelter
	dist       []int  // cell index -> distance to the shelter in its component
	trans      [][4]int // cell index -> [up, down, left, right] neighbor cell index, or -1
}

// neighbor returns the cell index at (x, y) if it is a walkable cell, else -1.
func (r *Region) neighbor(cellOf map[Coordinate]int, x, y int) int {
	if y < 0 || y >= len(r.grid) || x < 0 || x >= len(r.grid[y]) {
		return -1
	}
	n, ok := cellOf[Coordinate{X: x, Y: y}]
	if !ok {
		return -1
	}
	return n
}

func buildRegion(grid []string) *Region {
	r := &Region{grid: grid}
	cellOf := make(map[Coordinate]int)

	for y := 0; y < len(grid); y++ {
		for x := 0; x < len(grid[y]); x++ {
			ch := grid[y][x]
			if ch == '#' {
				continue
			}
			idx := len(r.cellCoords)
			cellOf[Coordinate{X: x, Y: y}] = idx
			r.cellCoords = append(r.cellCoords, Coordinate{X: x, Y: y})
			if ch == '@' {
				r.robots = append(r.robots, idx)
			}
		}
	}
	r.numCells = len(r.cellCoords)
	r.isShelter = make([]bool, r.numCells)
	for idx, coord := range r.cellCoords {
		if grid[coord.Y][coord.X] == 'S' {
			r.isShelter[idx] = true
		}
	}

	// Transition table: for each cell, the neighbor cell in each direction.
	r.trans = make([][4]int, r.numCells)
	for idx, coord := range r.cellCoords {
		r.trans[idx][0] = r.neighbor(cellOf, coord.X, coord.Y-1) // up
		r.trans[idx][1] = r.neighbor(cellOf, coord.X, coord.Y+1) // down
		r.trans[idx][2] = r.neighbor(cellOf, coord.X-1, coord.Y) // left
		r.trans[idx][3] = r.neighbor(cellOf, coord.X+1, coord.Y) // right
	}

	// dist: multi-source BFS from every shelter. Because each component holds
	// exactly one shelter, this gives each cell the distance to its own
	// shelter -- the single-robot lower bound used by the heuristic.
	r.dist = make([]int, r.numCells)
	for i := range r.dist {
		r.dist[i] = -1
	}
	queue := make([]int, 0)
	for i := 0; i < r.numCells; i++ {
		if r.isShelter[i] {
			r.dist[i] = 0
			queue = append(queue, i)
		}
	}
	for head := 0; head < len(queue); head++ {
		cur := queue[head]
		for d := 0; d < 4; d++ {
			n := r.trans[cur][d]
			if n == -1 || r.dist[n] != -1 {
				continue
			}
			r.dist[n] = r.dist[cur] + 1
			queue = append(queue, n)
		}
	}
	return r
}

// heuristic is an admissible (and consistent) lower bound on the remaining
// broadcasts: every robot still needs at least its own shortest-path distance
// to its shelter, and they share one broadcast stream, so the total is at
// least the maximum of those distances.
func (r *Region) heuristic(cells []int) int {
	m := 0
	for _, c := range cells {
		if r.dist[c] > m {
			m = r.dist[c]
		}
	}
	return m
}

func (r *Region) isGoal(cells []int) bool {
	for _, c := range cells {
		if !r.isShelter[c] {
			return false
		}
	}
	return true
}

// applyBroadcast returns the state after sending direction d to every robot.
// Each robot moves to its neighbor in direction d if that cell is walkable,
// otherwise it stays. Because each component holds a single robot, no robot's
// target is ever occupied by another, so no collision check is needed. It
// reports whether any robot actually moved.
func (r *Region) applyBroadcast(cells []int, d int) ([]int, bool) {
	next := make([]int, len(cells))
	moved := false
	for i, c := range cells {
		n := r.trans[c][d]
		if n == -1 {
			next[i] = c
		} else {
			next[i] = n
			moved = true
		}
	}
	return next, moved
}

// encodeState gives a state a hashable string key.
func encodeState(cells []int) string {
	var b strings.Builder
	for i, c := range cells {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(strconv.Itoa(c))
	}
	return b.String()
}

// node is an open-set entry in A*.
type node struct {
	f     int
	g     int
	key   string
	cells []int
}

type aHeap []node

func (h aHeap) Len() int            { return len(h) }
func (h aHeap) Less(i, j int) bool  { if h[i].f != h[j].f { return h[i].f < h[j].f }; return h[i].g > h[j].g }
func (h aHeap) Swap(i, j int)       { h[i], h[j] = h[j], h[i] }
func (h *aHeap) Push(x any)         { *h = append(*h, x.(node)) }
func (h *aHeap) Pop() any {
	old := *h
	n := len(old)
	item := old[n-1]
	*h = old[:n-1]
	return item
}

// solve runs A* over the joint state (tuple of robot positions) and returns the
// minimum number of broadcasts, the number of states expanded, and the elapsed
// time. Returns -1 if no solution is found (shouldn't happen for valid input).
func (r *Region) solve() (int, int, time.Duration) {
	start := time.Now()

	startCells := make([]int, len(r.robots))
	copy(startCells, r.robots)
	startKey := encodeState(startCells)

	gScore := make(map[string]int)
	gScore[startKey] = 0
	closed := make(map[string]struct{})

	open := &aHeap{}
	heap.Push(open, node{f: r.heuristic(startCells), g: 0, key: startKey, cells: startCells})

	expanded := 0
	for open.Len() > 0 {
		cur := heap.Pop(open).(node)
		if _, done := closed[cur.key]; done {
			continue
		}
		closed[cur.key] = struct{}{}
		expanded++

		if r.isGoal(cur.cells) {
			return cur.g, expanded, time.Since(start)
		}

		for d := 0; d < 4; d++ {
			next, moved := r.applyBroadcast(cur.cells, d)
			if !moved {
				continue
			}
			nextKey := encodeState(next)
			if _, done := closed[nextKey]; done {
				continue
			}
			tentative := cur.g + 1
			if old, ok := gScore[nextKey]; ok && old <= tentative {
				continue
			}
			gScore[nextKey] = tentative
			heap.Push(open, node{f: tentative + r.heuristic(next), g: tentative, key: nextKey, cells: next})
		}
	}
	return -1, expanded, time.Since(start)
}

func main() {
	filename := "input"
	if len(os.Args) > 1 {
		filename = os.Args[1]
	}
	regions := load_regions_from_file(filename)

	product := 1
	for i, grid := range regions {
		if len(grid) == 0 {
			continue
		}
		r := buildRegion(grid)
		answer, expanded, elapsed := r.solve()
		if answer < 0 {
			log.Fatalf("region %d: no solution found", i)
		}
		product *= answer
		fmt.Printf("region %d: %d instructions (expanded %d states in %s)\n", i, answer, expanded, elapsed)
		fmt.Printf("  product so far: %d\n", product)
	}
	fmt.Println(product)
}
