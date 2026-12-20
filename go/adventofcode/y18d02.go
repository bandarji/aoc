package adventofcode

import "strings"

func y18d02(input string, part int) (answer int) {
	twos, threes := 0, 0
	for word := range strings.SplitSeq(input, "\n") {
		inner2s, inner3s := y18d02FindTwosAndThrees(word)
		twos += inner2s
		threes += inner3s
	}
	answer = twos * threes
	return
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
