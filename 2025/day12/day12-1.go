package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"
)

// Orientation is one rotation/reflection of a shape, normalized so that its
// topmost-leftmost filled cell sits at (0,0). Cells are stored as offsets
// (x, y) from that origin.
type Orientation struct {
	w, h  int
	cells []int    // pairs of x,y, row-major order within the bounding box
	mask  []uint32 // for each row, a bitmask of which x are filled (assumes w <= 31)
	// ax, ay is the offset of the first filled cell in raster order, within the
	// bounding box. Anchoring this cell on the first free cell is what makes the
	// search both complete and non-redundant.
	ax, ay int
}

type Shape struct {
	index int
	cells int // area
	oris  []Orientation
}

func parseShape(idx int, rows []string) Shape {
	raw := make([][]bool, len(rows))
	maxw := 0
	for _, r := range rows {
		if len(r) > maxw {
			maxw = len(r)
		}
	}
	for y, r := range rows {
		raw[y] = make([]bool, maxw)
		for x, c := range []byte(r) {
			if c == '#' {
				raw[y][x] = true
			}
		}
	}

	seen := map[string]bool{}
	oris := make([]Orientation, 0, 8)
	cur := raw
	for flip := 0; flip < 2; flip++ {
		for rot := 0; rot < 4; rot++ {
			n := normalize(cur)
			key := orientKey(n)
			if !seen[key] {
				seen[key] = true
				pad(n)
				oris = append(oris, makeOrientation(n))
			}
			cur = rotate90(cur)
		}
		cur = reflect(cur)
	}
	return Shape{index: idx, cells: countFilled(raw), oris: oris}
}

// reflect flips a grid horizontally.
func reflect(rows [][]bool) [][]bool {
	out := make([][]bool, len(rows))
	for y, row := range rows {
		nr := make([]bool, len(row))
		for x, v := range row {
			nr[len(row)-1-x] = v
		}
		out[y] = nr
	}
	return out
}

// pad makes every row the same width.
func pad(rows [][]bool) {
	w := 0
	for _, r := range rows {
		if len(r) > w {
			w = len(r)
		}
	}
	for y, r := range rows {
		for len(r) < w {
			rows[y] = append(rows[y], false)
		}
	}
}

// normalize crops a grid to its bounding box of filled cells, so the
// topmost-leftmost filled cell is exactly at (0,0).
func normalize(rows [][]bool) [][]bool {
	minY, maxY, minX, maxX := -1, -1, -1, -1
	for y, r := range rows {
		for x, v := range r {
			if v {
				if minY == -1 || y < minY {
					minY = y
				}
				if y > maxY {
					maxY = y
				}
				if minX == -1 || x < minX {
					minX = x
				}
				if x > maxX {
					maxX = x
				}
			}
		}
	}
	if minY == -1 {
		return [][]bool{{false}}
	}
	out := make([][]bool, 0, maxY-minY+1)
	for y := minY; y <= maxY; y++ {
		nr := make([]bool, 0, maxX-minX+1)
		for x := minX; x <= maxX; x++ {
			nr = append(nr, x < len(rows[y]) && rows[y][x])
		}
		out = append(out, nr)
	}
	return out
}

func countFilled(rows [][]bool) int {
	n := 0
	for _, r := range rows {
		for _, v := range r {
			if v {
				n++
			}
		}
	}
	return n
}

func allEmpty(row []bool) bool {
	for _, v := range row {
		if v {
			return false
		}
	}
	return true
}

func rotate90(rows [][]bool) [][]bool {
	if len(rows) == 0 {
		return rows
	}
	h := len(rows)
	w := 0
	for _, r := range rows {
		if len(r) > w {
			w = len(r)
		}
	}
	out := make([][]bool, w)
	for x := 0; x < w; x++ {
		out[x] = make([]bool, h)
		for y := 0; y < h; y++ {
			// rotate clockwise: new[x][y] = old[h-1-y][x]
			if x < len(rows[y]) && rows[y][x] {
				out[x][h-1-y] = true
			}
		}
	}
	return out
}

func orientKey(rows [][]bool) string {
	var sb strings.Builder
	for _, r := range rows {
		for _, v := range r {
			if v {
				sb.WriteByte('#')
			} else {
				sb.WriteByte('.')
			}
		}
		sb.WriteByte('\n')
	}
	return sb.String()
}

func makeOrientation(rows [][]bool) Orientation {
	o := Orientation{w: 0, h: len(rows)}
	for _, r := range rows {
		if len(r) > o.w {
			o.w = len(r)
		}
	}
	for y := range rows {
		for x := range rows[y] {
			if rows[y][x] {
				o.cells = append(o.cells, x, y)
			}
		}
	}
	o.mask = make([]uint32, o.h)
	for y, r := range rows {
		for x, v := range r {
			if v {
				o.mask[y] |= 1 << uint(x)
			}
		}
	}
	// cells is already in raster order, so the first pair is the anchor.
	if len(o.cells) >= 2 {
		o.ax, o.ay = o.cells[0], o.cells[1]
	}
	return o
}

type Region struct {
	w, h   int
	counts []int
}

// parseFile reads the puzzle input: a list of shapes, then the regions.
func parseFile(path string) ([]*Shape, []*Region) {
	b, err := os.ReadFile(path)
	if err != nil {
		log.Fatal(err)
	}

	var shapes []*Shape
	var regions []*Region
	curIdx := -1
	var curRows []string

	flush := func() {
		if curIdx >= 0 && len(curRows) > 0 {
			s := parseShape(curIdx, curRows)
			shapes = append(shapes, &s)
			curRows = nil
		}
	}

	for _, raw := range strings.Split(string(b), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		colon := strings.Index(line, ":")
		if colon < 0 {
			if curIdx >= 0 {
				curRows = append(curRows, line)
			}
			continue
		}
		head := line[:colon]
		if strings.Contains(head, "x") {
			// Region line: "WxH: n n n n n n"
			flush()
			curIdx = -1
			wh := strings.Split(head, "x")
			w, e1 := strconv.Atoi(wh[0])
			h, e2 := strconv.Atoi(wh[1])
			if e1 != nil || e2 != nil {
				log.Fatalf("bad region %q", line)
			}
			var counts []int
			for _, p := range strings.Fields(line[colon+1:]) {
				n, err := strconv.Atoi(p)
				if err != nil {
					log.Fatalf("bad count in %q", line)
				}
				counts = append(counts, n)
			}
			regions = append(regions, &Region{w: w, h: h, counts: counts})
			continue
		}
		// Shape header: "N:"
		if n, err := strconv.Atoi(head); err == nil {
			flush()
			curIdx = n
			curRows = nil
			continue
		}
	}
	flush()
	return shapes, regions
}

func main() {
	path := "orig-input"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	shapes, regions := parseFile(path)

	fits := 0
	timing := os.Getenv("TIME_REGIONS") != ""
	for i, r := range regions {
		start := time.Now()
		ok := regionFits(r, shapes)
		if timing {
			fmt.Fprintf(os.Stderr, "region %d %dx%d -> %v (%v)\n", i, r.w, r.h, ok, time.Since(start))
		}
		if ok {
			fits++
		}
	}
	fmt.Println(fits)
}

func readAll(path string) []string {
	b, err := os.ReadFile(path)
	if err != nil {
		log.Fatal(err)
	}
	return strings.Split(string(b), "\n")
}

func groupShapeRows(lines []string) [][]string {
	var groups [][]string
	curIdx := -1
	for _, l := range lines {
		l = strings.TrimSpace(l)
		if l == "" {
			continue
		}
		if strings.HasSuffix(l, ":") {
			if n, err := strconv.Atoi(strings.TrimSuffix(l, ":")); err == nil {
				curIdx = n
				groups = append(groups, nil)
				continue
			}
		}
		if strings.Contains(l, "x") && strings.Contains(l, ":") {
			curIdx = -1
			continue
		}
		if curIdx >= 0 {
			g := len(groups) - 1
			if g >= 0 {
				groups[g] = append(groups[g], l)
			}
		}
	}
	return groups
}

func regionFits(r *Region, shapes []*Shape) bool {
	// counts are indexed by shape index in the input
	remaining := make([]int, len(shapes))
	totalArea := 0
	totalPieces := 0
	for idx, n := range r.counts {
		if idx < len(shapes) {
			remaining[shapes[idx].index] = n
			totalArea += shapes[shapes[idx].index].cells * n
			totalPieces += n
		}
	}
	if totalArea > r.w*r.h {
		return false
	}
	if totalPieces == 0 {
		return true
	}

	// One bitmask per row; assumes width <= 64.
	grid := make([]uint64, r.h)
	blocked := make([]uint64, r.h)
	return search(grid, blocked, r.w*r.h, r, shapes, remaining)
}

func remainingTotal(rem []int) int {
	s := 0
	for _, v := range rem {
		s += v
	}
	return s
}

// search places the remaining pieces so that every piece is entirely inside the
// region and no two pieces overlap.
//
// Invariant: cells may legitimately be left empty, so we cannot demand that the
// first free cell be covered. Instead we pick the first free cell (fx, fy) in
// raster order and branch:
//
//  1. leave (fx, fy) permanently empty, or
//  2. cover it with some remaining piece, positioned so that no cell of that
//     piece falls earlier in raster order than (fx, fy).
//
// Rule 2 keeps the search from revisiting the same packing in different orders
// (a piece is only ever placed at the earliest free cell it touches), while
// rule 1 preserves completeness for regions with slack.
func search(grid []uint64, blocked []uint64, freeCells int, r *Region, shapes []*Shape, remaining []int) bool {
	if remainingTotal(remaining) == 0 {
		return true
	}

	// Find first cell that is neither covered nor permanently blocked.
	fx, fy := -1, -1
scan:
	for y := 0; y < r.h; y++ {
		avail := ^grid[y] & ^blocked[y]
		if r.w < 64 {
			avail &= (1 << uint(r.w)) - 1
		}
		for x := 0; x < r.w; x++ {
			if avail&(1<<uint(x)) != 0 {
				fx, fy = x, y
				break scan
			}
		}
	}
	if fx == -1 {
		// Every cell is filled or blocked, but pieces remain: fail.
		return false
	}

	// Prune: the pieces still to place must fit in the remaining free cells.
	if remainingArea(shapes, remaining) > freeCells {
		return false
	}

	// Place a piece covering (fx, fy) FIRST. Only if every placement fails do we
	// consider leaving the cell empty. Trying the skip branch first is what made
	// the search explore 2^(w*h) ways to leave cells empty before placing
	// anything.
	target := fy*r.w + fx
	for si := range shapes {
		sh := shapes[si]
		if remaining[sh.index] == 0 {
			continue
		}
		for oi := range sh.oris {
			o := &sh.oris[oi]
			// The piece must reach (fx, fy) from one of its own cells.
			for ci := 0; ci < len(o.cells); ci += 2 {
				ax, ay := fx-o.cells[ci], fy-o.cells[ci+1]
				if ax < 0 || ay < 0 || ay+o.h > r.h || ax+o.w > r.w {
					continue
				}
				if !coversFirst(grid, blocked, r, o, ax, ay, target) {
					continue
				}
				if !canPlace(grid, blocked, r, o, ax, ay) {
					continue
				}
				apply(grid, r, *o, ax, ay, true)
				remaining[sh.index]--
				if search(grid, blocked, freeCells-sh.cells, r, shapes, remaining) {
					return true
				}
				remaining[sh.index]++
				apply(grid, r, *o, ax, ay, false)
			}
		}
	}

	// Last resort: leave (fx, fy) empty.
	blocked[fy] |= 1 << uint(fx)
	ok := search(grid, blocked, freeCells-1, r, shapes, remaining)
	blocked[fy] &= ^(1 << uint(fx))
	return ok
}

func remainingArea(shapes []*Shape, remaining []int) int {
	s := 0
	for _, sh := range shapes {
		s += sh.cells * remaining[sh.index]
	}
	return s
}

// coversFirst reports whether the placement at (ax, ay) has (targetIndex) as its
// earliest cell in raster order, among cells that are still free or blocked.
func coversFirst(grid []uint64, blocked []uint64, r *Region, o *Orientation, ax, ay, target int) bool {
	for i := 0; i < len(o.cells); i += 2 {
		x := ax + o.cells[i]
		y := ay + o.cells[i+1]
		if x < 0 || y < 0 || x >= r.w || y >= r.h {
			return false
		}
		idx := y*r.w + x
		if idx >= target {
			continue
		}
		// An earlier cell of this piece must already be taken; otherwise we
		// would be filling the grid out of order.
		if grid[y]&(1<<uint(x)) == 0 && blocked[y]&(1<<uint(x)) == 0 {
			return false
		}
	}
	return true
}

func canPlace(grid []uint64, blocked []uint64, r *Region, o *Orientation, ax, ay int) bool {
	// ax, ay is where the orientation's (0,0) goes.
	if ax+o.w > r.w || ay+o.h > r.h || ax < 0 || ay < 0 {
		return false
	}
	for i := 0; i < len(o.cells); i += 2 {
		x := ax + o.cells[i]
		y := ay + o.cells[i+1]
		if y < 0 || y >= r.h || x < 0 || x >= r.w {
			return false
		}
		if grid[y]&(1<<uint(x)) != 0 || blocked[y]&(1<<uint(x)) != 0 {
			return false
		}
	}
	return true
}

func apply(grid []uint64, r *Region, o Orientation, ax, ay int, set bool) {
	for i := 0; i < len(o.cells); i += 2 {
		x := ax + o.cells[i]
		y := ay + o.cells[i+1]
		if set {
			grid[y] |= 1 << uint(x)
		} else {
			grid[y] &= ^(1 << uint(x))
		}
	}
}
