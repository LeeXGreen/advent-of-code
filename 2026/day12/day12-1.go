package main

import (
	"container/heap"
	"fmt"
	"log"
	"math"
	"os"
	"strings"
)

// Solved using a local LLM

// Day 12 part 1: fewest steps from the leftmost column to the rightmost column
// of the workshop after 8 recursive expansions and a final mundane deployment.
//
// The final grid is 19^10 x 19^10, so it is never built. Instead we keep, for
// every room type and every expansion level, a 4x4 table:
//
//	dist[level][room][fromSide][toSide] = fewest steps from any opening on
//	fromSide of that room's deployment to any opening on toSide
//
// This is enough because every room in the input has exactly one opening per
// outer wall, all at the same offset (the middle), so a room only ever touches
// the outside world through its four sides - the interior is invisible to its
// neighbours. See doors() for the check that enforces that assumption.
//
// One level of composition is a shortest-path problem over "one node per
// (subroom, side)" (4*n*n nodes): travel inside a subroom costs what the
// previous level's table says, and crossing a shared wall from one subroom's
// door to the facing door of its neighbour costs one step.

const inf int64 = math.MaxInt64 / 4

// side indices
const (
	left = iota
	right
	up
	down
)

type dist4 [4][4]int64

type room struct {
	name byte
	tmpl [][]int  // recursive map: [row][col] -> index into the room slice
	mund []string // mundane shape: '#' walls, '.' floor
	door [4][2]int
}

func main() {
	path := "input"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	const expansions = 8

	rooms, index, n := parse(path)
	start, ok := index['T']
	if !ok {
		log.Fatalf("%s: no room \"T\" to deploy recursively", path)
	}
	checkDoorsAligned(rooms)

	// answers for the toy input (5x5 rooms, deployed from room T): the first
	// four were found by breadth-first search on the fully expanded grid, the
	// last one is the worked example from the problem statement
	toyAnswers := map[int]int64{0: 40, 1: 222, 2: 1168, 3: 6006, 8: 19472200}

	fmt.Printf("%s: %d room types, %dx%d rooms\n", path, len(rooms), n, n)

	level0 := baseTables(rooms, n)
	tables := level0
	for level := 1; level <= expansions+1; level++ {
		tables = compose(tables, rooms, n)
		steps := tables[start][left][right]
		fmt.Printf("%2d expansion(s): %d steps\n", level-1, steps)
		if want, known := toyAnswers[level-1]; known && n == 5 {
			if steps != want {
				log.Fatalf("toy check failed at %d expansion(s): got %d, want %d", level-1, steps, want)
			}
		}
	}
	if n == 5 {
		fmt.Println("all toy checks passed")
	}
	fmt.Printf("answer: %d\n", tables[start][left][right])
}

// parse reads the schematic: for each room, the first grid is its recursive
// map of room names, the second is its mundane walls and floors.
func parse(path string) ([]room, map[byte]int, int) {
	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatal(err)
	}
	lines := strings.Split(string(data), "\n")

	type rawRoom struct {
		name string
		tmpl []string
		mund []string
	}
	var raws []rawRoom
	n := 0

	for i, header := range lines {
		header = strings.TrimSpace(header)
		if !strings.HasPrefix(header, `Room "`) {
			continue
		}
		open := strings.IndexByte(header, '"')
		closing := strings.IndexByte(header[open+1:], '"')
		if open < 0 || closing < 0 {
			log.Fatalf("line %d: cannot read room name from %q", i+1, header)
		}
		name := header[open+1 : open+1+closing]
		if len(name) != 1 {
			log.Fatalf("line %d: room names must be a single character, got %q", i+1, name)
		}

		var rows []string
		size := 0
		for j := i + 1; j < len(lines); j++ {
			row := strings.TrimSpace(lines[j])
			if strings.HasPrefix(row, `Room "`) {
				break
			}
			if row == "" {
				continue
			}
			if size == 0 {
				size = len(row)
			}
			if len(row) != size {
				log.Fatalf("line %d: expected a row of %d characters, got %q", j+1, size, row)
			}
			rows = append(rows, row)
			if len(rows) == 2*size {
				break
			}
		}
		if len(rows) != 2*size {
			log.Fatalf("room %q: expected %d grid rows, found %d", name, 2*size, len(rows))
		}
		if n == 0 {
			n = size
		} else if n != size {
			log.Fatalf("room %q is %dx%d, but the other rooms are %dx%d", name, size, size, n, n)
		}
		raws = append(raws, rawRoom{name: name, tmpl: rows[:size], mund: rows[size:]})
	}
	if len(raws) == 0 {
		log.Fatalf("no rooms found in %s", path)
	}

	index := make(map[byte]int, len(raws))
	rooms := make([]room, 0, len(raws))
	for _, raw := range raws {
		if _, dup := index[raw.name[0]]; dup {
			log.Fatalf("room %q is defined more than once", raw.name)
		}
		index[raw.name[0]] = len(rooms)
		rooms = append(rooms, room{name: raw.name[0], mund: raw.mund})
	}
	for k, raw := range raws {
		grid := make([][]int, n)
		for i, row := range raw.tmpl {
			grid[i] = make([]int, n)
			for j := 0; j < n; j++ {
				id, ok := index[row[j]]
				if !ok {
					log.Fatalf("room %q references undefined room %q", raw.name, string(row[j]))
				}
				grid[i][j] = id
			}
		}
		rooms[k].tmpl = grid
		rooms[k].door = doors(rooms[k].mund, n)
	}
	return rooms, index, n
}

// doors finds the single opening on each outer wall of a mundane room.
func doors(mund []string, n int) [4][2]int {
	var found [4][2]int
	for s := range found {
		found[s] = [2]int{-1, -1}
	}
	var count [4]int
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			if mund[i][j] != '.' {
				continue
			}
			side := -1
			switch {
			case j == 0:
				side = left
			case j == n-1:
				side = right
			case i == 0:
				side = up
			case i == n-1:
				side = down
			}
			if side >= 0 {
				count[side]++
				found[side] = [2]int{i, j}
			}
		}
	}
	for s, c := range count {
		if c != 1 {
			log.Fatalf("expected exactly one opening on side %d of a mundane room, found %d", s, c)
		}
	}
	return found
}

// checkDoorsAligned makes sure every room type opens at the same offsets, which
// is what lets two neighbouring rooms always share a doorway. If a future input
// breaks this, the seam edges in compose would have to match doors by position.
func checkDoorsAligned(rooms []room) {
	for _, r := range rooms {
		if r.door != rooms[0].door {
			log.Fatalf("room %q opens at %v but room %q opens at %v: rooms would not share doorways",
				r.name, r.door, rooms[0].name, rooms[0].door)
		}
	}
}

// baseTables is level 0: a single mundane room, whose four doors are connected
// (or not) however its interior walls allow.
func baseTables(rooms []room, n int) []dist4 {
	tables := make([]dist4, len(rooms))
	for k, r := range rooms {
		for s := 0; s < 4; s++ {
			steps := bfsRoom(r.mund, n, r.door[s])
			for t := 0; t < 4; t++ {
				target := r.door[t]
				if steps[target[0]*n+target[1]] < 0 {
					tables[k][s][t] = inf
				} else {
					tables[k][s][t] = int64(steps[target[0]*n+target[1]])
				}
			}
		}
	}
	return tables
}

// bfsRoom counts steps between floor cells inside one mundane room.
func bfsRoom(mund []string, n int, from [2]int) []int {
	steps := make([]int, n*n)
	for i := range steps {
		steps[i] = -1
	}
	queue := make([]int, 0, n*n)
	start := from[0]*n + from[1]
	steps[start] = 0
	queue = append(queue, start)
	for head := 0; head < len(queue); head++ {
		cell := queue[head]
		i, j := cell/n, cell%n
		for _, d := range [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
			ni, nj := i+d[0], j+d[1]
			if ni < 0 || ni >= n || nj < 0 || nj >= n || mund[ni][nj] != '.' {
				continue
			}
			if steps[ni*n+nj] >= 0 {
				continue
			}
			steps[ni*n+nj] = steps[cell] + 1
			queue = append(queue, ni*n+nj)
		}
	}
	return steps
}

type edge struct {
	to    int
	steps int64
}

// compose adds one level of recursive expansion.
func compose(prev []dist4, rooms []room, n int) []dist4 {
	node := func(i, j, side int) int { return (i*n+j)*4 + side }
	nodes := 4 * n * n
	next := make([]dist4, len(rooms))

	for k, r := range rooms {
		adj := make([][]edge, nodes)
		for i := 0; i < n; i++ {
			for j := 0; j < n; j++ {
				table := prev[r.tmpl[i][j]]
				for s := 0; s < 4; s++ {
					for t := 0; t < 4; t++ {
						// a door is never reached by leaving through the door it
						// came in on, so the diagonal is not needed as an edge
						if s == t || table[s][t] >= inf {
							continue
						}
						from := node(i, j, s)
						adj[from] = append(adj[from], edge{node(i, j, t), table[s][t]})
					}
				}
				if j+1 < n {
					a, b := node(i, j, right), node(i, j+1, left)
					adj[a] = append(adj[a], edge{b, 1})
					adj[b] = append(adj[b], edge{a, 1})
				}
				if i+1 < n {
					a, b := node(i, j, down), node(i+1, j, up)
					adj[a] = append(adj[a], edge{b, 1})
					adj[b] = append(adj[b], edge{a, 1})
				}
			}
		}

		// openings on the outside of the deployment being built
		var border [4][]int
		for i := 0; i < n; i++ {
			border[left] = append(border[left], node(i, 0, left))
			border[right] = append(border[right], node(i, n-1, right))
		}
		for j := 0; j < n; j++ {
			border[up] = append(border[up], node(0, j, up))
			border[down] = append(border[down], node(n-1, j, down))
		}

		var table dist4
		for s := 0; s < 4; s++ {
			steps := dijkstra(adj, border[s])
			for t := 0; t < 4; t++ {
				if t == s {
					continue
				}
				best := inf
				for _, v := range border[t] {
					if steps[v] < best {
						best = steps[v]
					}
				}
				table[s][t] = best
			}
		}
		next[k] = table
	}
	return next
}

// dijkstra finds the fewest steps from a set of start nodes (all at zero cost)
// to every node of the graph.
func dijkstra(adj [][]edge, starts []int) []int64 {
	steps := make([]int64, len(adj))
	for i := range steps {
		steps[i] = inf
	}
	queue := &priorityQueue{}
	for _, s := range starts {
		steps[s] = 0
		*queue = append(*queue, nodeAt{s: 0, at: s})
	}
	heap.Init(queue)
	for queue.Len() > 0 {
		current := heap.Pop(queue).(nodeAt)
		if current.s > steps[current.at] {
			continue
		}
		for _, e := range adj[current.at] {
			if through := current.s + e.steps; through < steps[e.to] {
				steps[e.to] = through
				heap.Push(queue, nodeAt{through, e.to})
			}
		}
	}
	return steps
}

type nodeAt struct {
	s  int64
	at int
}

type priorityQueue []nodeAt

func (q priorityQueue) Len() int           { return len(q) }
func (q priorityQueue) Less(i, j int) bool { return q[i].s < q[j].s }
func (q priorityQueue) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *priorityQueue) Push(x any)        { *q = append(*q, x.(nodeAt)) }
func (q *priorityQueue) Pop() any {
	old := *q
	last := len(old) - 1
	popped := old[last]
	*q = old[:last]
	return popped
}
