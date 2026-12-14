package main

// Implemented using Claude Code with a local Qwen4 model
// I solved part 1 without the use of LLMs! :)

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
	"strings"
)

// An instruction is one of:
//   acc = acc + X        (add)
//   acc = X - acc        (sub)
// optionally guarded by "if acc < C" or "if acc > C".
//
// Part 2 asks: how many starting values of acc produce a final acc of 2026?
//
// Strategy: walk the instructions backwards, maintaining the set of "before"
// values that could lead to the target. Represent that set as a sorted list of
// disjoint, non-adjacent integer intervals so huge ranges stay cheap.

type iv struct{ lo, hi int64 }

type instr struct {
	subtract bool  // true: "X - acc"; false: "acc + X"
	x        int64
	cond     byte // 0 = none, '<' or '>'
	c       int64
}

func parseInstr(line string) instr {
	cond := byte(0)
	var c int64
	op := line
	if idx := strings.Index(line, " if "); idx >= 0 {
		op = line[:idx]
		condStr := line[idx+4:]
		parts := strings.Fields(condStr)
		if len(parts) >= 3 {
			if parts[1] == "<" {
				cond = '<'
			} else {
				cond = '>'
			}
			c, _ = strconv.ParseInt(parts[2], 10, 64)
		}
	}

	eq := strings.Index(op, "=")
	rhs := strings.TrimSpace(op[eq+1:])

	var subtract bool
	var x int64
	if strings.Contains(rhs, " + ") {
		parts := strings.Split(rhs, " + ")
		x, _ = strconv.ParseInt(strings.TrimSpace(parts[1]), 10, 64)
		subtract = false
	} else if strings.Contains(rhs, " - ") {
		parts := strings.Split(rhs, " - ")
		x, _ = strconv.ParseInt(strings.TrimSpace(parts[0]), 10, 64)
		subtract = true
	}

	return instr{subtract: subtract, x: x, cond: cond, c: c}
}

// shift every interval by d: [lo,hi] -> [lo+d, hi+d]
func shift(ivs []iv, d int64) []iv {
	out := make([]iv, len(ivs))
	for i, v := range ivs {
		out[i] = iv{v.lo + d, v.hi + d}
	}
	return out
}

// reflect the set about x: [lo,hi] -> [x-hi, x-lo]
func reflect(ivs []iv, x int64) []iv {
	out := make([]iv, len(ivs))
	for i, v := range ivs {
		out[i] = iv{x - v.hi, x - v.lo}
	}
	return out
}

// intersect with [c, inf)
func clipAtLeast(ivs []iv, c int64) []iv {
	var out []iv
	for _, v := range ivs {
		if v.hi < c {
			continue
		}
		lo := v.lo
		if lo < c {
			lo = c
		}
		out = append(out, iv{lo, v.hi})
	}
	return out
}

// intersect with (-inf, c]
func clipAtMost(ivs []iv, c int64) []iv {
	var out []iv
	for _, v := range ivs {
		if v.lo > c {
			continue
		}
		hi := v.hi
		if hi > c {
			hi = c
		}
		out = append(out, iv{v.lo, hi})
	}
	return out
}

// sort and merge overlapping/adjacent intervals
func merge(ivs []iv) []iv {
	if len(ivs) == 0 {
		return nil
	}
	sort.Slice(ivs, func(i, j int) bool {
		if ivs[i].lo != ivs[j].lo {
			return ivs[i].lo < ivs[j].lo
		}
		return ivs[i].hi < ivs[j].hi
	})
	out := []iv{ivs[0]}
	for _, v := range ivs[1:] {
		last := &out[len(out)-1]
		if v.lo <= last.hi+1 {
			if v.hi > last.hi {
				last.hi = v.hi
			}
		} else {
			out = append(out, v)
		}
	}
	return out
}

// preimage of the set S under one instruction, i.e. all "before" values a
// such that running the instruction on a lands in S.
func applyInstrReverse(in instr, S []iv) []iv {
	if in.cond == 0 {
		if in.subtract {
			return merge(reflect(S, in.x))
		}
		return merge(shift(S, -in.x))
	}

	// conditional: split into the "condition met" and "condition not met" branches
	if in.cond == '<' {
		if in.subtract {
			// X - acc < c  =>  acc > X - c
			part1 := clipAtMost(reflect(S, in.x), in.c-1)
			// pass-through: acc >= c and acc in S
			part2 := clipAtLeast(S, in.c)
			return merge(append(part1, part2...))
		}
		// acc + X < c  =>  acc < c - X
		part1 := clipAtMost(shift(S, -in.x), in.c-1)
		part2 := clipAtLeast(S, in.c)
		return merge(append(part1, part2...))
	}

	// '>'
	if in.subtract {
		// X - acc > c  =>  acc < X - c
		part1 := clipAtLeast(reflect(S, in.x), in.c+1)
		part2 := clipAtMost(S, in.c)
		return merge(append(part1, part2...))
	}
	// acc + X > c  =>  acc > c - X
	part1 := clipAtLeast(shift(S, -in.x), in.c+1)
	part2 := clipAtMost(S, in.c)
	return merge(append(part1, part2...))
}

func main() {
	file, err := os.Open("orig-input")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			lines = append(lines, line)
		}
	}
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	instrs := make([]instr, 0, len(lines))
	for _, line := range lines {
		instrs = append(instrs, parseInstr(line))
	}

	// S starts as the target value at the "end" of the program
	S := []iv{{2026, 2026}}

	for i := len(instrs) - 1; i >= 0; i-- {
		S = applyInstrReverse(instrs[i], S)
	}

	var count int64
	for _, v := range S {
		count += v.hi - v.lo + 1
	}
	fmt.Println("number of valid location IDs:", count)
}
