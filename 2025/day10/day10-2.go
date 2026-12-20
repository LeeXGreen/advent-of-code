package main

import (
	"bufio"
	"fmt"
	"log"
	"math/big"
	"os"
	"strconv"
)

type Button struct {
	indexes []int
}

type Machine struct {
	desiredState []bool

	desiredJoltageCounters []int

	buttons []Button
}

func parse_line(line string) Machine {
	parsingLightState := false
	parsingButton := false
	parsingButtons := false
	parsingJoltage := false

	machine := Machine{}

	var buttonIndexes []int
	var currentIndex []rune
	var currentJoltage []rune

	for _, c := range line {
		if c == '[' {
			parsingLightState = true
		} else if parsingLightState {
			if c == ']' {
				parsingLightState = false
				parsingButtons = true
			} else if c == '.' {
				machine.desiredState = append(machine.desiredState, false)
			} else if c == '#' {
				machine.desiredState = append(machine.desiredState, true)
			}
		} else if parsingButton {
			if c == ')' {
				parsingButton = false

				theInt, err := strconv.Atoi(string(currentIndex))
				if err != nil {
					fmt.Println("Conversion error", err)
				}
				buttonIndexes = append(buttonIndexes, theInt)

				button := Button{indexes: buttonIndexes}
				machine.buttons = append(machine.buttons, button)

				buttonIndexes = make([]int, 0)
				currentIndex = make([]rune, 0)
			} else if c == ',' {
				theInt, err := strconv.Atoi(string(currentIndex))
				if err != nil {
					fmt.Println("Conversion error", err)
				}
				buttonIndexes = append(buttonIndexes, theInt)
				currentIndex = make([]rune, 0)
			} else {
				currentIndex = append(currentIndex, c)
			}
		} else if parsingButtons {
			if c == '(' {
				parsingButton = true
				buttonIndexes = make([]int, 0)
			} else if c == '{' {
				parsingJoltage = true
				parsingButtons = false
				currentIndex = make([]rune, 0)
			}
		} else if parsingJoltage {
			if c == '}' {
				theInt, err := strconv.Atoi(string(currentJoltage))
				if err != nil {
					fmt.Println("Conversion error", err)
				}
				machine.desiredJoltageCounters = append(machine.desiredJoltageCounters, theInt)

				parsingJoltage = false
			} else if c == ',' {
				theInt, err := strconv.Atoi(string(currentJoltage))
				if err != nil {
					fmt.Println("Conversion error", err)
				}
				machine.desiredJoltageCounters = append(machine.desiredJoltageCounters, theInt)
				currentJoltage = make([]rune, 0)
			} else {
				currentJoltage = append(currentJoltage, c)
			}
		}
	}

	return machine
}

// floorDiv returns floor(p/q). Go's / truncates toward zero, which differs
// from floor division when p and q have opposite signs.
func floorDiv(p, q int64) int64 {
	d := p / q
	if p%q != 0 && (p < 0) != (q < 0) {
		d--
	}
	return d
}

// ceilDiv returns ceil(p/q).
func ceilDiv(p, q int64) int64 {
	return -floorDiv(-p, q)
}

// fewestPressesForJoltage solves for the minimum total button presses needed
// to hit the desired joltage counters exactly. If x_b is the number of times
// button b is pressed, we need A*x = target with x >= 0 integers, where
// A[c][b] = 1 when button b increments counter c. That is a tiny integer
// linear system (at most a handful of free variables), so we solve it with
// exact rational Gaussian elimination and then search the solution lattice
// instead of the (astronomically large) space of counter states.
func fewestPressesForJoltage(m Machine) int {
	numJoltage := len(m.desiredJoltageCounters)
	if numJoltage == 0 {
		panic("0 joltages is invalid")
	}
	numButtons := len(m.buttons)

	// mat is the augmented system [A | target] over the rationals.
	mat := make([][]*big.Rat, numJoltage)
	for c := range mat {
		mat[c] = make([]*big.Rat, numButtons+1)
		for b := range mat[c] {
			mat[c][b] = new(big.Rat)
		}
		mat[c][numButtons] = big.NewRat(int64(m.desiredJoltageCounters[c]), 1)
	}
	for b, button := range m.buttons {
		for _, c := range button.indexes {
			mat[c][b].SetInt64(1)
		}
	}

	// Row reduce to RREF, tracking the pivot columns.
	rank := 0
	pivotCols := make([]int, 0, numButtons)
	for col := 0; col < numButtons && rank < numJoltage; col++ {
		pivotRow := -1
		for r := rank; r < numJoltage; r++ {
			if mat[r][col].Sign() != 0 {
				pivotRow = r
				break
			}
		}
		if pivotRow < 0 {
			continue
		}
		mat[rank], mat[pivotRow] = mat[pivotRow], mat[rank]
		// copy the pivot value: the normalization loop below mutates the cell
		// pv points at once it reaches it
		pv := new(big.Rat).Set(mat[rank][col])
		for _, cell := range mat[rank] {
			cell.Quo(cell, pv)
		}
		for r := 0; r < numJoltage; r++ {
			if r == rank || mat[r][col].Sign() == 0 {
				continue
			}
			// same here: the elimination zeroes mat[r][col] mid-loop, and f
			// would point right at it
			f := new(big.Rat).Set(mat[r][col])
			for j, cell := range mat[r] {
				cell.Sub(cell, new(big.Rat).Mul(f, mat[rank][j]))
			}
		}
		pivotCols = append(pivotCols, col)
		rank++
	}

	// A leftover all-zero row with a nonzero target means no solution.
	for r := rank; r < numJoltage; r++ {
		if mat[r][numButtons].Sign() != 0 {
			panic("machine has no solution")
		}
	}

	// In RREF every pivot variable is determined by the free ones:
	//   x_pivot_i = U_i - sum_j Mf[i][j] * x_free_j
	// Requiring each pivot value >= 0 gives one inequality per pivot row, and
	// the total number of presses becomes
	//   U0 + sum_j c_j * x_free_j   with   c_j = 1 - sum_i Mf[i][j]
	// (the 1 counts the free variable itself).
	pivotIsSet := make(map[int]bool, len(pivotCols))
	for _, col := range pivotCols {
		pivotIsSet[col] = true
	}
	freeCols := make([]int, 0, numButtons-len(pivotCols))
	for col := 0; col < numButtons; col++ {
		if !pivotIsSet[col] {
			freeCols = append(freeCols, col)
		}
	}
	d := len(freeCols)

	U := make([]*big.Rat, rank)
	Mf := make([][]*big.Rat, rank)
	for i := 0; i < rank; i++ {
		U[i] = mat[i][numButtons]
		Mf[i] = make([]*big.Rat, d)
		for j := 0; j < d; j++ {
			Mf[i][j] = mat[i][freeCols[j]]
		}
	}

	U0 := new(big.Rat)
	for i := 0; i < rank; i++ {
		U0.Add(U0, U[i])
	}

	if d == 0 {
		// Unique solution: it must already be non-negative integers.
		for i := 0; i < rank; i++ {
			if !U[i].IsInt() || U[i].Sign() < 0 {
				panic("machine has no solution")
			}
		}
		if !U0.Num().IsInt64() {
			panic("solution too large for int64")
		}
		return int(U0.Num().Int64())
	}

	// Scale everything to integers by the lcm of all denominators so the
	// search below runs on plain int64 arithmetic.
	D := big.NewInt(1)
	lcmWithDenom := func(r *big.Rat) {
		den := r.Denom()
		g := new(big.Int).GCD(nil, nil, D, den)
		D.Mul(D.Div(D, g), den)
	}
	for i := 0; i < rank; i++ {
		lcmWithDenom(U[i])
		for j := 0; j < d; j++ {
			lcmWithDenom(Mf[i][j])
		}
	}
	cj := make([]*big.Rat, d)
	for j := 0; j < d; j++ {
		colSum := new(big.Rat)
		for i := 0; i < rank; i++ {
			colSum.Add(colSum, Mf[i][j])
		}
		cj[j] = new(big.Rat).Sub(big.NewRat(1, 1), colSum)
		lcmWithDenom(cj[j])
	}
	if !D.IsInt64() {
		panic("scaling factor too large for int64")
	}
	Di := D.Int64()

	toI64 := func(r *big.Rat) int64 {
		scaled := new(big.Rat).Mul(r, new(big.Rat).SetInt(D))
		if !scaled.IsInt() {
			panic("scaled value is not an integer")
		}
		n := scaled.Num()
		if !n.IsInt64() {
			panic("scaled value too large for int64")
		}
		return n.Int64()
	}

	// rows: sum_j a[i][j]*x_j <= b[i], equivalent to pivot_i >= 0
	a := make([][]int64, rank)
	b := make([]int64, rank)
	for i := 0; i < rank; i++ {
		a[i] = make([]int64, d)
		for j := 0; j < d; j++ {
			a[i][j] = toI64(Mf[i][j])
		}
		b[i] = toI64(U[i])
	}
	c := make([]int64, d)
	for j := 0; j < d; j++ {
		c[j] = toI64(cj[j])
	}
	U0s := toI64(U0)

	// Every press bumps at least one counter, so the total number of presses
	// can never exceed the sum of the targets; that bounds every button count.
	safeUB := int64(0)
	for _, t := range m.desiredJoltageCounters {
		safeUB += int64(t)
	}
	lo := make([]int64, d)
	hi := make([]int64, d)
	for j := range hi {
		hi[j] = safeUB
	}
	x := make([]int64, d)
	best := int64(0)
	found := false

	// tighten(j) assumes x[0..j-1] are assigned and narrows the [lo, hi]
	// bounds of the remaining free variables using the rows. It returns false
	// when no assignment of the remaining variables can satisfy a row.
	tighten := func(j int) bool {
		for i := 0; i < rank; i++ {
			rem := b[i]
			for k := 0; k < j; k++ {
				rem -= a[i][k] * x[k]
			}
			// minimum possible contribution of unassigned vars, optionally
			// excluding one of them
			minContrib := func(exclude int) int64 {
				s := int64(0)
				for k := j; k < d; k++ {
					if k == exclude {
						continue
					}
					if a[i][k] > 0 {
						s += a[i][k] * lo[k]
					} else {
						s += a[i][k] * hi[k]
					}
				}
				return s
			}
			if minContrib(-1) > rem {
				return false
			}
			for k := j; k < d; k++ {
				ak := a[i][k]
				if ak == 0 {
					continue
				}
				others := minContrib(k)
				if ak > 0 {
					nh := floorDiv(rem-others, ak)
					if nh < hi[k] {
						hi[k] = nh
						if hi[k] < lo[k] {
							return false
						}
					}
				} else {
					nl := ceilDiv(rem-others, ak)
					if nl > lo[k] {
						lo[k] = nl
						if lo[k] > hi[k] {
							return false
						}
					}
				}
			}
		}
		return true
	}

	var dfs func(j int, curTotal int64)
	dfs = func(j int, curTotal int64) {
		// Even taking the best possible value for every remaining variable,
		// we cannot beat the best solution found so far. Note curTotal must
		// carry the U0 constant, or this prunes valid improvements whenever
		// U0 is negative.
		if found {
			minRest := int64(0)
			for k := j; k < d; k++ {
				if c[k] < 0 {
					minRest += c[k] * hi[k]
				}
			}
			if curTotal+minRest >= best {
				return
			}
		}
		if j == d {
			// All free variables are set: every pivot must come out as a
			// non-negative integer. b[i] - sum_j a[i][j]*x_j is D times the
			// i-th pivot value, so it must be >= 0 and divisible by D.
			for i := 0; i < rank; i++ {
				v := b[i]
				for k := 0; k < d; k++ {
					v -= a[i][k] * x[k]
				}
				if v < 0 || v%Di != 0 {
					return
				}
			}
			if !found || curTotal < best {
				best = curTotal
				found = true
			}
			return
		}
		savedLo := make([]int64, d-j)
		savedHi := make([]int64, d-j)
		copy(savedLo, lo[j:])
		copy(savedHi, hi[j:])
		for v := lo[j]; v <= hi[j]; v++ {
			x[j] = v
			if tighten(j + 1) {
				dfs(j+1, curTotal+c[j]*v)
			}
			copy(lo[j:], savedLo)
			copy(hi[j:], savedHi)
		}
		x[j] = 0
	}

	if !tighten(0) {
		panic("machine has no solution")
	}
	dfs(0, U0s)
	if !found {
		panic("machine has no solution")
	}
	return int(best / Di)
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

	sum := 0

	for _, ln := range lines {
		machine := parse_line(ln)
		sum += fewestPressesForJoltage(machine)
	}

	fmt.Println(sum)
}
