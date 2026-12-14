package main

// Generated using Claude Code with local model Qwen3.8-27B-etc
// I solved part 1 completely without the assistance of LLMs :)

// Day 9, part 2: repair every damaged trace so that all traces form a single closed loop.
//
// Approach:
//
//  1. Run the part-1 iterative deduction. Every cell it fixes is forced in any valid
//     full repair, so the remaining damaged cells are the only freedom we have.
//     (On the real input this leaves 1875 damaged cells in 239 small components.)
//
//  2. The fixed traces form "arcs": maximal chains of mutually connected known traces.
//     Each arc meets the damaged world at exactly two "transition points" (TPs), its two
//     ends. A TP is a known trace cell whose one end points into a damaged cell.
//
//  3. For each damaged-cell component, enumerate every internally valid filling:
//     every damaged cell gets a shape such that all connections are mutual, every cell
//     connects in exactly two directions, and the filling contains no closed loop of
//     damaged cells only. Each filling pairs the component's TPs into "dot segments".
//
//  4. Global search. The known arcs give a fixed matching M1 over all TPs; choosing a
//     filling for a component adds a matching M2 over that component's TPs. The union
//     M1 ∪ M2 is a 2-regular graph (a disjoint union of cycles) and we need exactly one
//     cycle. We DFS over the components with a roll-back union-find, adding each
//     filling's edges one by one. An edge whose endpoints are already connected would
//     close a cycle, which is only legal as the final edge (when exactly one component
//     remains). If a choice leads to the single cycle, no partial sum can ever close a
//     cycle early, so valid solutions are never pruned; anything that does close a
//     cycle early is provably infeasible.
//
// The result is verified independently: every connection is mutual and all trace cells
// form exactly one connected cycle.

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"sort"
)

type cellPos struct{ x, y int }

// directions: 0=N 1=E 2=S 3=W
var shapeDirs = map[rune][]int{
	'|': {0, 2},
	'-': {1, 3},
	'F': {2, 1},
	'7': {2, 3},
	'L': {0, 1},
	'J': {0, 3},
}
var allShapes = []rune{'|', '-', 'F', '7', 'L', 'J'}
var dirDelta = [][2]int{{0, -1}, {1, 0}, {0, 1}, {-1, 0}}

func isTrace(c byte) bool {
	switch c {
	case '|', '-', 'F', '7', 'L', 'J':
		return true
	}
	return false
}
func isSet(c byte) bool { return isTrace(c) || c == '#' }

func shapeHas(sh rune, d int) bool {
	for _, v := range shapeDirs[sh] {
		if v == d {
			return true
		}
	}
	return false
}

func loadBoard(fn string) []string {
	var g []string
	f, err := os.Open(fn)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	for sc.Scan() {
		g = append(g, sc.Text())
	}
	if err := sc.Err(); err != nil {
		log.Fatal(err)
	}
	return g
}

// ---------- Part 1: iterative deduction (same logic as day9-1) ----------

func deduceCell(g []string, x, y int) rune {
	if isSet(g[y][x]) {
		return 0
	}
	H := [4]int{-1, -1, -1, -1} // -1 unknown, 0 known-no, 1 known-yes
	for d := 0; d < 4; d++ {
		nx, ny := x+dirDelta[d][0], y+dirDelta[d][1]
		if nx < 0 || ny < 0 || nx >= len(g[0]) || ny >= len(g) {
			H[d] = 0
			continue
		}
		n := g[ny][nx]
		if isSet(n) {
			if shapeHas(rune(n), (d+2)%4) {
				H[d] = 1
			} else {
				H[d] = 0
			}
		}
	}
	for _, sh := range allShapes {
		ct := 0
		ok := true
		for d := 0; d < 4; d++ {
			if H[d] == 1 {
				ct++
				if !shapeHas(sh, d) {
					ok = false
				}
			}
		}
		if ok && ct == 2 {
			return sh
		}
	}
	for _, sh := range allShapes {
		cf := 0
		ok := true
		for d := 0; d < 4; d++ {
			if H[d] == 0 {
				cf++
				if shapeHas(sh, d) {
					ok = false
				}
			}
		}
		if ok && cf == 2 {
			return sh
		}
	}
	return 0
}

func deduceAll(g []string) {
	for {
		prog := false
		for y := range g {
			for x := range g[y] {
				if r := deduceCell(g, x, y); r != 0 {
					b := []byte(g[y])
					b[x] = byte(r)
					g[y] = string(b)
					prog = true
				}
			}
		}
		if !prog {
			break
		}
	}
}

// allowedShapes returns the shapes a damaged cell may take given its fixed neighbors
// (off-grid, obstructions, and known traces), ignoring damaged neighbors for now.
func allowedShapes(g []string, c cellPos) []rune {
	must := [4]int{-1, -1, -1, -1} // -1 free, 0 must-not connect, 1 must connect
	for d := 0; d < 4; d++ {
		nx, ny := c.x+dirDelta[d][0], c.y+dirDelta[d][1]
		if nx < 0 || ny < 0 || nx >= len(g[0]) || ny >= len(g) {
			must[d] = 0
		} else if isSet(g[ny][nx]) {
			if shapeHas(rune(g[ny][nx]), (d+2)%4) {
				must[d] = 1
			} else {
				must[d] = 0
			}
		}
	}
	var out []rune
	for _, sh := range allShapes {
		ok := true
		for d := 0; d < 4; d++ {
			if must[d] == 1 && !shapeHas(sh, d) {
				ok = false
			}
			if must[d] == 0 && shapeHas(sh, d) {
				ok = false
			}
		}
		if ok {
			out = append(out, sh)
		}
	}
	return out
}

// ---------- known arcs & transition points ----------

type TP struct {
	arc int
	d   int // direction from the known cell to the damaged cell
	dot cellPos
}

// buildKnownArcs finds the connected components of mutually connected known traces
// (the arcs) and the transition points: known cells that point into a damaged cell.
func buildKnownArcs(g []string) (arcOf [][]int, tps []TP, numArcs int) {
	n, m := len(g), len(g[0])
	arcOf = make([][]int, n)
	for i := range arcOf {
		arcOf[i] = make([]int, m)
		for j := range arcOf[i] {
			arcOf[i][j] = -1
		}
	}
	visited := make([][]bool, n)
	for i := range visited {
		visited[i] = make([]bool, m)
	}
	aid := 0
	for y := 0; y < n; y++ {
		for x := 0; x < m; x++ {
			if !isTrace(g[y][x]) || visited[y][x] {
				continue
			}
			stack := [][2]int{{x, y}}
			visited[y][x] = true
			for len(stack) > 0 {
				c := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				arcOf[c[1]][c[0]] = aid
				for d := 0; d < 4; d++ {
					nx, ny := c[0]+dirDelta[d][0], c[1]+dirDelta[d][1]
					if nx < 0 || ny < 0 || nx >= m || ny >= n || visited[ny][nx] {
						continue
					}
					if isTrace(g[ny][nx]) && shapeHas(rune(g[c[1]][c[0]]), d) && shapeHas(rune(g[ny][nx]), (d+2)%4) {
						visited[ny][nx] = true
						stack = append(stack, [2]int{nx, ny})
					}
				}
			}
			aid++
		}
	}
	for y := 0; y < n; y++ {
		for x := 0; x < m; x++ {
			if !isTrace(g[y][x]) {
				continue
			}
			for d := 0; d < 4; d++ {
				if !shapeHas(rune(g[y][x]), d) {
					continue
				}
				nx, ny := x+dirDelta[d][0], y+dirDelta[d][1]
				if nx < 0 || ny < 0 || nx >= m || ny >= n {
					continue
				}
				if g[ny][nx] == '.' {
					tps = append(tps, TP{arc: arcOf[y][x], d: d, dot: cellPos{nx, ny}})
				}
			}
		}
	}
	return arcOf, tps, aid
}

// ---------- per-component filling enumeration ----------

type Option struct {
	edges  [][2]int // the M2 edges this filling induces, as pairs of TP ids
	shapes map[cellPos]rune
}

func mutualOK(a cellPos, ash rune, b cellPos, bsh rune) bool {
	dx, dy := b.x-a.x, b.y-a.y
	var d int
	for i := 0; i < 4; i++ {
		if dirDelta[i][0] == dx && dirDelta[i][1] == dy {
			d = i
			break
		}
	}
	return shapeHas(ash, d) == shapeHas(bsh, (d+2)%4)
}

// deriveEdges turns a complete assignment of a component into its M2 edges (pairs of
// TPs) by walking each damaged-cell path from one exit to the other. It returns
// false if the assignment is invalid (dangling connection or a closed loop made of
// damaged cells only).
func deriveEdges(g []string, cells []cellPos, assign map[cellPos]rune, tps []TP, tpsAtDot map[cellPos][]int) ([][2]int, bool) {
	n, m := len(g), len(g[0])
	exits := make(map[cellPos][]int, len(cells))
	adj := make(map[cellPos][]cellPos, len(cells))
	for _, c := range cells {
		sh := assign[c]
		for _, d := range shapeDirs[sh] {
			nb := cellPos{c.x + dirDelta[d][0], c.y + dirDelta[d][1]}
			if nb.x < 0 || nb.y < 0 || nb.x >= m || nb.y >= n {
				return nil, false
			}
			if g[nb.y][nb.x] == '.' {
				adj[c] = append(adj[c], nb)
			} else if isTrace(g[nb.y][nb.x]) {
				tp := -1
				for _, ti := range tpsAtDot[c] {
					if tps[ti].d == (d+2)%4 {
						tp = ti
					}
				}
				if tp == -1 {
					return nil, false // dangling connection to a non-transition known cell
				}
				exits[c] = append(exits[c], tp)
			} else {
				return nil, false // connection into an obstruction
			}
		}
	}
	usedTP := make([]bool, len(tps))
	visited := make(map[cellPos]bool, len(cells))
	var edges [][2]int
	for _, c := range cells {
		if len(exits[c]) == 2 {
			// a single damaged cell bridging two known cells
			if usedTP[exits[c][0]] || usedTP[exits[c][1]] {
				return nil, false
			}
			edges = append(edges, [2]int{exits[c][0], exits[c][1]})
			usedTP[exits[c][0]] = true
			usedTP[exits[c][1]] = true
			visited[c] = true
			continue
		}
		if len(exits[c]) == 1 && !usedTP[exits[c][0]] {
			// walk the damaged-cell path from c to the other exit
			startTP := exits[c][0]
			cur := c
			prev := cellPos{}
			prevSet := false
			for {
				visited[cur] = true
				var next cellPos
				nextSet := false
				for _, nb := range adj[cur] {
					if prevSet && nb == prev {
						continue
					}
					next = nb
					nextSet = true
					break
				}
				if !nextSet {
					if cur == c {
						return nil, false
					}
					if len(exits[cur]) != 1 || usedTP[exits[cur][0]] {
						return nil, false
					}
					edges = append(edges, [2]int{startTP, exits[cur][0]})
					usedTP[startTP] = true
					usedTP[exits[cur][0]] = true
					break
				}
				prev, prevSet = cur, true
				cur = next
			}
		}
	}
	for _, c := range cells {
		if !visited[c] {
			return nil, false // a loop of damaged cells only
		}
	}
	for _, c := range cells {
		for _, e := range exits[c] {
			if !usedTP[e] {
				return nil, false
			}
		}
	}
	return edges, true
}

// enumerateOptions finds every valid filling of one damaged-cell component using
// backtracking with forward checking over the small per-cell shape domains.
func enumerateOptions(g []string, cells []cellPos, tps []TP, tpsAtDot map[cellPos][]int) []Option {
	n, m := len(g), len(g[0])
	dom := make(map[cellPos][]rune, len(cells))
	for _, c := range cells {
		dom[c] = allowedShapes(g, c)
		if len(dom[c]) == 0 {
			return nil
		}
	}
	inComp := make(map[cellPos]bool, len(cells))
	for _, c := range cells {
		inComp[c] = true
	}
	neigh := make(map[cellPos][]cellPos, len(cells))
	for _, c := range cells {
		for d := 0; d < 4; d++ {
			nb := cellPos{c.x + dirDelta[d][0], c.y + dirDelta[d][1]}
			if nb.x < 0 || nb.y < 0 || nb.x >= m || nb.y >= n {
				continue
			}
			if inComp[nb] {
				neigh[c] = append(neigh[c], nb)
			}
		}
	}
	assign := make(map[cellPos]rune, len(cells))
	var opts []Option
	var bt func(depth int)
	bt = func(depth int) {
		if depth == len(cells) {
			if edges, ok := deriveEdges(g, cells, assign, tps, tpsAtDot); ok {
				shapes := make(map[cellPos]rune, len(cells))
				for c, sh := range assign {
					shapes[c] = sh
				}
				opts = append(opts, Option{edges: edges, shapes: shapes})
			}
			return
		}
		best := cellPos{}
		bestLen := 1 << 30
		for _, c := range cells {
			if _, done := assign[c]; done {
				continue
			}
			if len(dom[c]) < bestLen {
				bestLen = len(dom[c])
				best = c
				if bestLen == 1 {
					break
				}
			}
		}
		for _, sh := range dom[best] {
			ok := true
			for _, nb := range neigh[best] {
				if psh, done := assign[nb]; done && !mutualOK(best, sh, nb, psh) {
					ok = false
					break
				}
			}
			if !ok {
				continue
			}
			assign[best] = sh
			type save struct{ c cellPos; old []rune }
			var saved []save
			fcOK := true
			for _, nb := range neigh[best] {
				if _, done := assign[nb]; done {
					continue
				}
				old := dom[nb]
				nd := old[:0:0]
				for _, s2 := range old {
					if mutualOK(nb, s2, best, sh) {
						nd = append(nd, s2)
					}
				}
				if len(nd) == 0 {
					fcOK = false
					break
				}
				saved = append(saved, save{nb, old})
				dom[nb] = nd
			}
			if fcOK {
				bt(depth + 1)
			}
			for i := len(saved) - 1; i >= 0; i-- {
				dom[saved[i].c] = saved[i].old
			}
			delete(assign, best)
		}
	}
	bt(0)
	return opts
}

// ---------- main ----------

func main() {
	g := loadBoard("input")
	n, m := len(g), len(g[0])
	deduceAll(g)

	arcOf, tps, numArcs := buildKnownArcs(g)
	_ = arcOf

	// every arc must have exactly two transition points
	tpCount := make([]int, numArcs)
	for _, tp := range tps {
		tpCount[tp.arc]++
	}
	for a, c := range tpCount {
		if c != 2 {
			log.Fatalf("arc %d has %d transition points (want 2)", a, c)
		}
	}

	// damaged-cell components
	compOf := make([][]int, n)
	for i := range compOf {
		compOf[i] = make([]int, m)
		for j := range compOf[i] {
			compOf[i][j] = -1
		}
	}
	var dotComps [][]cellPos
	for y := 0; y < n; y++ {
		for x := 0; x < m; x++ {
			if g[y][x] != '.' || compOf[y][x] != -1 {
				continue
			}
			var cells []cellPos
			stack := []cellPos{{x, y}}
			compOf[y][x] = len(dotComps)
			for len(stack) > 0 {
				c := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				cells = append(cells, c)
				for d := 0; d < 4; d++ {
					nx, ny := c.x+dirDelta[d][0], c.y+dirDelta[d][1]
					if nx < 0 || ny < 0 || nx >= m || ny >= n {
						continue
					}
					if g[ny][nx] == '.' && compOf[ny][nx] == -1 {
						compOf[ny][nx] = len(dotComps)
						stack = append(stack, cellPos{nx, ny})
					}
				}
			}
			dotComps = append(dotComps, cells)
		}
	}
	numDotComps := len(dotComps)

	tpsAtDot := make(map[cellPos][]int)
	for i, tp := range tps {
		tpsAtDot[tp.dot] = append(tpsAtDot[tp.dot], i)
	}
	tpsInComp := make([]int, numDotComps)
	for _, tp := range tps {
		ci := compOf[tp.dot.y][tp.dot.x]
		tpsInComp[ci]++
	}
	for ci, t := range tpsInComp {
		if t%2 != 0 || t == 0 {
			log.Fatalf("damaged component %d has %d transition points (want even, > 0)", ci, t)
		}
	}

	// M1: for each TP, the other TP at the other end of the same known arc
	m1 := make([]int, len(tps))
	arcTPs := make(map[int][]int)
	for i, tp := range tps {
		arcTPs[tp.arc] = append(arcTPs[tp.arc], i)
	}
	for _, list := range arcTPs {
		m1[list[0]] = list[1]
		m1[list[1]] = list[0]
	}

	// enumerate the fillings of every damaged-cell component
	var compOptions [][]Option
	for ci, cells := range dotComps {
		opts := enumerateOptions(g, cells, tps, tpsAtDot)
		if len(opts) == 0 {
			log.Fatalf("damaged component %d has no valid filling", ci)
		}
		compOptions = append(compOptions, opts)
	}

	// ---------- global search ----------
	numTPs := len(tps)
	parent := make([]int, numTPs)
	sz := make([]int, numTPs)
	for i := range parent {
		parent[i] = i
		sz[i] = 1
	}
	find := func(x int) int {
		for parent[x] != x {
			x = parent[x]
		}
		return x
	}
	compCount := numTPs
	for i := 0; i < numTPs; i++ {
		if i < m1[i] {
			ra, rb := find(i), find(m1[i])
			if sz[ra] < sz[rb] {
				ra, rb = rb, ra
			}
			parent[rb] = ra
			sz[ra] += sz[rb]
			compCount--
		}
	}

	// process components with the fewest options first
	order := make([]int, numDotComps)
	for i := range order {
		order[i] = i
	}
	sort.Slice(order, func(i, j int) bool { return len(compOptions[order[i]]) < len(compOptions[order[j]]) })

	chosen := make([]int, numDotComps)
	type ufEdge struct{ ra, rb int }
	var ufStack []ufEdge
	revertTo := func(depth int) {
		for len(ufStack) > depth {
			en := ufStack[len(ufStack)-1]
			ufStack = ufStack[:len(ufStack)-1]
			parent[en.rb] = en.rb
			sz[en.ra] -= sz[en.rb]
		}
	}
	nodes := int64(0)

	var dfs func(pos, cc int) bool
	dfs = func(pos, cc int) bool {
		nodes++
		if nodes&(1<<20-1) == 0 {
			fmt.Fprintf(os.Stderr, "search nodes: %d\n", nodes)
		}
		if pos == numDotComps {
			return cc == 1
		}
		ci := order[pos]
		baseDepth := len(ufStack)
		for oi := range compOptions[ci] {
			opt := &compOptions[ci][oi]
			// add the option's edges one by one; an edge closing a cycle is only
			// legal when exactly one component remains (the final edge)
			feasible := true
			newCC := cc
			for _, e := range opt.edges {
				ra, rb := find(e[0]), find(e[1])
				if ra == rb {
					if newCC != 1 {
						feasible = false
						break
					}
					// final close: component count unchanged
				} else {
					if sz[ra] < sz[rb] {
						ra, rb = rb, ra
					}
					parent[rb] = ra
					sz[ra] += sz[rb]
					ufStack = append(ufStack, ufEdge{ra, rb})
					newCC--
				}
			}
			if !feasible {
				revertTo(baseDepth)
				continue
			}
			chosen[ci] = oi
			if dfs(pos+1, newCC) {
				return true
			}
			revertTo(baseDepth)
		}
		return false
	}

	if !dfs(0, compCount) {
		log.Fatal("no solution found")
	}
	fmt.Printf("solution found after %d search nodes\n", nodes)

	// reconstruct the repaired board
	for ci := range dotComps {
		opt := compOptions[ci][chosen[ci]]
		for c, sh := range opt.shapes {
			b := []byte(g[c.y])
			b[c.x] = byte(sh)
			g[c.y] = string(b)
		}
	}

	// independent verification: every connection mutual, all traces one cycle
	bad := 0
	traceCount := 0
	start := cellPos{-1, -1}
	for y := 0; y < n; y++ {
		for x := 0; x < m; x++ {
			if !isTrace(g[y][x]) {
				continue
			}
			traceCount++
			if start.x < 0 {
				start = cellPos{x, y}
			}
			for d := 0; d < 4; d++ {
				if !shapeHas(rune(g[y][x]), d) {
					continue
				}
				nx, ny := x+dirDelta[d][0], y+dirDelta[d][1]
				if nx < 0 || ny < 0 || nx >= m || ny >= n || !shapeHas(rune(g[ny][nx]), (d+2)%4) {
					bad++
				}
			}
		}
	}
	seen := make([][]bool, n)
	for i := range seen {
		seen[i] = make([]bool, m)
	}
	visited := 0
	stack := []cellPos{start}
	seen[start.y][start.x] = true
	for len(stack) > 0 {
		c := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		visited++
		for d := 0; d < 4; d++ {
			nx, ny := c.x+dirDelta[d][0], c.y+dirDelta[d][1]
			if nx < 0 || ny < 0 || nx >= m || ny >= n {
				continue
			}
			if isTrace(g[ny][nx]) && !seen[ny][nx] && shapeHas(rune(g[c.y][c.x]), d) && shapeHas(rune(g[ny][nx]), (d+2)%4) {
				seen[ny][nx] = true
				stack = append(stack, cellPos{nx, ny})
			}
		}
	}
	if bad != 0 {
		log.Fatalf("verification failed: %d dangling connections", bad)
	}
	if visited != traceCount {
		log.Fatalf("verification failed: traces are %d components, want 1 (visited %d of %d)",
			traceCount-visited+1, visited, traceCount)
	}

	cost := map[rune]int{'|': 2, '-': 3, 'F': 5, '7': 7, 'L': 11, 'J': 13}
	total := 0
	for y := 0; y < n; y++ {
		for x := 0; x < m; x++ {
			if c, okc := cost[rune(g[y][x])]; okc {
				total += c * (1 + y + 1000*x)
			}
		}
	}
	fmt.Printf("would take %d microseconds to print\n", total)

	for _, line := range g {
		fmt.Println(line)
	}
}
