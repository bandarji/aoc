package adventofcode

import (
	"fmt"
	"strings"
)

func y18d02(input string, part int) (answer string) {
	if part == 1 {
		twos, threes := 0, 0
		for word := range strings.SplitSeq(input, "\n") {
			inner2s, inner3s := y18d02FindTwosAndThrees(word)
			twos += inner2s
			threes += inner3s
		}
		answer = fmt.Sprintf("%d", twos*threes)
	} else {
		answer = y18d02Part2(input)
	}
	return
}

func y18d02Part2(input string) string {
	lines := strings.Split(input, "\n")
	for i := 0; i < len(lines)-1; i++ {
		for j := i + 1; j < len(lines); j++ {
			if response := y18d02FindOffByOne(lines[i], lines[j]); response != "" {
				return response
			}
		}
	}
	return ""
}

func y18d02FindOffByOne(s1, s2 string) string {
	diff := 0
	same := ""
	for i := range len(s1) {
		if s1[i] != s2[i] {
			diff++
		} else {
			same = fmt.Sprintf("%s%c", same, s1[i])
		}
	}
	if diff == 1 {
		return same
	}
	return ""
}

func y18d02FindTwosAndThrees(word string) (twos int, threes int) {
	freqs := map[rune]int{}
	for _, ch := range word {
		freqs[ch]++
	}
	for _, count := range freqs {
		if count == 2 {
			twos = 1
		}
		if count == 3 {
			threes = 1
		}
	}
	return
}
