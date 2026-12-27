package adventofcode

import (
	"fmt"
	"strings"
)

func y18d03(input string, part int) (answer int) {
	if part == 1 {
		answer = y18d03p1(input)
	} else {
		answer = y18d03p2(input)
	}
	return
}

func y18d03p1(input string) (overlap int) {
	seen := map[string]bool{}
	counted := map[string]bool{}
	for line := range strings.SplitSeq(input, "\n") {
		claimID, r, c, w, h := y18d03ParseInputLine(line)
		_ = claimID
		for i := range w {
			for j := range h {
				coordinates := fmt.Sprintf("%vx%v", r+i, c+j)
				if seen[coordinates] && !counted[coordinates] {
					overlap++
					counted[coordinates] = true
				}
				seen[coordinates] = true
			}
		}
	}
	return
}

func y18d03ParseInputLine(s string) (claimID, r, c, w, h int) {
	// #123 @ 3,2: 5x4
	fields := strings.Fields(s)
	claimID = strToInt(fields[0][1:])
	rcParts := strings.Split(fields[2], ",")
	whParts := strings.Split(fields[3], "x")
	r = strToInt(rcParts[0])
	c = strToInt(rcParts[1][:len(rcParts[1])-1])
	w = strToInt(whParts[0])
	h = strToInt(whParts[1])
	return
}

func y18d03p2(input string) (claimID int) {
	mapping := y18d03CreateMapping(input)
	for line := range strings.SplitSeq(input, "\n") {
		claimID = y18d03FindNoOverlap(mapping, line)
		if claimID != -1 {
			break
		}
	}
	return
}

func y18d03FindNoOverlap(mapping map[string]int, line string) (claimID int) {
	claimID, r, c, w, h := y18d03ParseInputLine(line)
	for i := range w {
		for j := range h {
			coordinates := fmt.Sprintf("%vx%v", r+i, c+j)
			if mapping[coordinates] != 1 {
				return -1
			}
		}
	}
	return claimID
}

func y18d03CreateMapping(input string) (mapping map[string]int) {
	mapping = map[string]int{}
	for line := range strings.SplitSeq(input, "\n") {
		claimID, r, c, w, h := y18d03ParseInputLine(line)
		_ = claimID
		for i := range w {
			for j := range h {
				coordinates := fmt.Sprintf("%vx%v", r+i, c+j)
				mapping[coordinates]++
			}
		}
	}
	return
}
