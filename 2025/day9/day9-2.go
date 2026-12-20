package main

import (
	"bufio"
	"cmp"
	"fmt"
	"log"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
)

type Point struct {
	x int
	y int
}

func makePoints(lines []string) []Point {
	points := make([]Point, 0, len(lines))
	for _, line := range lines {
		parts := strings.Split(line, ",")

		if len(parts) > 1 {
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

			points = append(points, Point{x: x, y: y})
		}
	}

	return points
}

func absInt(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func rectangleArea(a Point, b Point) int {
	xLen := absInt(a.x-b.x) + 1
	yLen := absInt(a.y-b.y) + 1
	return xLen * yLen
}

// A Segment is one edge of the loop between two consecutive red tiles.
// Edges are always axis-aligned: for a vertical segment, fixed is the x
// coordinate and lo..hi is the y range it covers (inclusive); for a
// horizontal segment, fixed is the y coordinate and lo..hi is the x
// range it covers.
type Segment struct {
	vertical bool
	fixed    int
	lo       int
	hi       int
}

func makeSegments(points []Point) (vertical, horizontal []Segment) {
	for i, p := range points {
		q := points[(i+1)%len(points)]
		if p.x == q.x {
			vertical = append(vertical, Segment{true, p.x, min(p.y, q.y), max(p.y, q.y)})
		} else {
			horizontal = append(horizontal, Segment{false, p.y, min(p.x, q.x), max(p.x, q.x)})
		}
	}
	return vertical, horizontal
}

// rectIsRedOrGreen reports whether every tile of the rectangle with
// opposite corners a and b is red or green, i.e. lies on the loop or
// inside it.
//
// Checking every tile is far too slow: the rectangle can span most of
// a ~100,000 x ~100,000 grid. Instead, note that:
//
//  1. If no loop segment passes through the open interior of the
//     rectangle (x1,x2) x (y1,y2), then the interior is entirely
//     inside or entirely outside the loop.
//  2. So it suffices to check a single interior point - the center -
//     for inside/outside.
//
// Segments that merely touch the rectangle's border or run along one
// of its edges are allowed; when an edge of the rectangle lies on the
// loop, the center test decides which side of the segment the
// rectangle is on.
func rectIsRedOrGreen(vertical, horizontal []Segment, a Point, b Point) bool {
	x1, x2 := min(a.x, b.x), max(a.x, b.x)
	y1, y2 := min(a.y, b.y), max(a.y, b.y)

	if x1 == x2 || y1 == y2 {
		return lineIsRedOrGreen(vertical, horizontal, x1, y1, x2, y2)
	}

	// 1. No segment may cross the open interior of the rectangle.
	//    A vertical segment (xs, ya..yb) crosses it when xs is
	//    strictly between x1 and x2 and its y range overlaps the
	//    open interval (y1, y2).
	for _, s := range vertical {
		if x1 < s.fixed && s.fixed < x2 && s.lo < y2 && y1 < s.hi {
			return false
		}
	}
	for _, s := range horizontal {
		if y1 < s.fixed && s.fixed < y2 && s.lo < x2 && x1 < s.hi {
			return false
		}
	}

	// 2. Count the crossings of a ray going right from the center
	//    point c = ((x1+x2)/2, (y1+y2)/2). The center can be a
	//    half-integer, so compare in doubled coordinates. A vertical
	//    segment is crossed under the usual half-open rule
	//    lo <= cy < hi. Odd crossings means inside.
	cx2, cy2 := x1+x2, y1+y2
	crossings := 0
	for _, s := range vertical {
		if 2*s.fixed > cx2 && 2*s.lo <= cy2 && cy2 < 2*s.hi {
			crossings++
		}
	}
	return crossings%2 == 1
}

// lineIsRedOrGreen handles a degenerate rectangle: two red tiles on
// the same row or column, so the "rectangle" is just a straight line
// of tiles. Every tile on the line must be on the loop or inside it.
func lineIsRedOrGreen(vertical, horizontal []Segment, x1, y1, x2, y2 int) bool {
	if y1 == y2 {
		return horizontalLineIsRedOrGreen(vertical, horizontal, y1, x1, x2)
	}
	return verticalLineIsRedOrGreen(vertical, horizontal, x1, y1, y2)
}

// verticalLineIsRedOrGreen walks down the line x == X from yLo to
// yHi, keeping track of whether each tile is on the loop or inside
// it. parity(y) counts the vertical segments strictly right of X that
// span row y (half-open at the top end); it only changes at the
// segments' endpoints, so those are collected up front as deltas.
func verticalLineIsRedOrGreen(vertical, horizontal []Segment, X, yLo, yHi int) bool {
	n := yHi - yLo + 1
	onLoop := make([]bool, n) // tile (X, y) sits on a loop segment
	delta := make([]int, n+1) // parity change from y-1 to y

	parity := 0
	for _, s := range vertical {
		if s.fixed <= X {
			continue
		}
		if s.lo <= yLo && yLo < s.hi {
			parity++
		}
		if s.lo > yLo && s.lo <= yHi {
			delta[s.lo-yLo]++
		}
		if s.hi > yLo && s.hi <= yHi {
			delta[s.hi-yLo]--
		}
	}

	for _, s := range vertical {
		if s.fixed == X {
			for y := max(s.lo, yLo); y <= min(s.hi, yHi); y++ {
				onLoop[y-yLo] = true
			}
		}
	}
	for _, s := range horizontal {
		if s.fixed >= yLo && s.fixed <= yHi && s.lo <= X && X <= s.hi {
			onLoop[s.fixed-yLo] = true
		}
	}

	for i := range onLoop {
		if !onLoop[i] && parity%2 == 0 {
			return false
		}
		if i+1 < n {
			parity += delta[i+1]
		}
	}
	return true
}

// horizontalLineIsRedOrGreen is the same sweep along y == Y from xLo
// to xHi. Here parity(x) counts the vertical segments strictly right
// of x that span row Y; walking right, it drops by one at every such
// segment's x coordinate.
func horizontalLineIsRedOrGreen(vertical, horizontal []Segment, Y, xLo, xHi int) bool {
	n := xHi - xLo + 1
	onLoop := make([]bool, n)
	delta := make([]int, n+1)

	parity := 0
	for _, s := range vertical {
		if s.lo > Y || Y >= s.hi {
			continue
		}
		if s.fixed > xLo {
			parity++
			if s.fixed <= xHi {
				delta[s.fixed-xLo]--
			}
		}
	}

	for _, s := range horizontal {
		if s.fixed == Y {
			for x := max(s.lo, xLo); x <= min(s.hi, xHi); x++ {
				onLoop[x-xLo] = true
			}
		}
	}
	for _, s := range vertical {
		if s.lo <= Y && Y <= s.hi && s.fixed >= xLo && s.fixed <= xHi {
			onLoop[s.fixed-xLo] = true
		}
	}

	for i := range onLoop {
		if !onLoop[i] && parity%2 == 0 {
			return false
		}
		if i+1 < n {
			parity += delta[i+1]
		}
	}
	return true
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

	vertical, horizontal := makeSegments(points)

	// Group every pair of red tiles by the area of the rectangle they
	// would form, then check the biggest rectangles first. The first
	// pair that passes is the answer.
	byArea := make(map[int][][2]Point, 0)
	numPairs := 0

	for i := 0; i < len(points); i++ {
		firstPoint := points[i]
		for j := i + 1; j < len(points); j++ {
			secondPoint := points[j]

			rectArea := rectangleArea(firstPoint, secondPoint)
			byArea[rectArea] = append(byArea[rectArea], [2]Point{firstPoint, secondPoint})
			numPairs++
		}
	}

	areas := slices.Collect(maps.Keys(byArea))
	slices.SortFunc(areas, func(a, b int) int {
		return cmp.Compare(b, a)
	})

	checked := 0
OuterLoop:
	for _, area := range areas {
		for _, pair := range byArea[area] {
			if rectIsRedOrGreen(vertical, horizontal, pair[0], pair[1]) {
				fmt.Println("max red/green area is", area)
				break OuterLoop
			}
			checked++
			if checked%100000 == 0 {
				fmt.Println("checked", checked, "of", numPairs, "pairs")
			}
		}
	}
}
