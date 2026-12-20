package adventofcode

import (
	"strings"
	"testing"
)

// abcdef contains no letters that appear exactly two or three times.
// bababc contains two a and three b, so it counts for both.
// abbcde contains two b, but no letter appears exactly three times.
// abcccd contains three c, but no letter appears exactly two times.
// aabcdd contains two a and two d, but it only counts once.
// abcdee contains two e.
// ababab contains three a and three b, but it only counts once.

var y18d02TestInputs = []string{
	"abcdef",
	"bababc",
	"abbcde",
	"abcccd",
	"aabcdd",
	"abcdee",
	"ababab",
}

func Test_y18d02FindTwosAndThrees(t *testing.T) {
	type args struct {
		word string
	}
	tests := []struct {
		name       string
		args       args
		wantTwos   int
		wantThrees int
	}{
		{
			name: "w1p1",
			args: args{
				word: y18d02TestInputs[0],
			},
			wantTwos:   0,
			wantThrees: 0,
		},
		{
			name: "w2p1",
			args: args{
				word: y18d02TestInputs[1],
			},
			wantTwos:   1,
			wantThrees: 1,
		},
		{
			name: "w3p1",
			args: args{
				word: y18d02TestInputs[2],
			},
			wantTwos:   1,
			wantThrees: 0,
		},
		{
			name: "w4p1",
			args: args{
				word: y18d02TestInputs[3],
			},
			wantTwos:   0,
			wantThrees: 1,
		},
		{
			name: "w5p1",
			args: args{
				word: y18d02TestInputs[4],
			},
			wantTwos:   1,
			wantThrees: 0,
		},
		{
			name: "w6p1",
			args: args{
				word: y18d02TestInputs[5],
			},
			wantTwos:   1,
			wantThrees: 0,
		},
		{
			name: "w7p1",
			args: args{
				word: y18d02TestInputs[6],
			},
			wantTwos:   0,
			wantThrees: 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotTwos, gotThrees := y18d02FindTwosAndThrees(tt.args.word)
			if gotTwos != tt.wantTwos {
				t.Errorf("y18d02FindTwosAndThrees() gotTwos = %v, want %v", gotTwos, tt.wantTwos)
			}
			if gotThrees != tt.wantThrees {
				t.Errorf("y18d02FindTwosAndThrees() gotThrees = %v, want %v", gotThrees, tt.wantThrees)
			}
		})
	}
}

func Test_y18d02(t *testing.T) {
	input := strings.Join(y18d02TestInputs, "\n")
	type args struct {
		input string
		part  int
	}
	tests := []struct {
		name       string
		args       args
		wantAnswer int
	}{
		{
			name: "p1",
			args: args{
				input: input,
				part:  1,
			},
			wantAnswer: 12,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if gotAnswer := y18d02(tt.args.input, tt.args.part); gotAnswer != tt.wantAnswer {
				t.Errorf("y18d02() = %v, want %v", gotAnswer, tt.wantAnswer)
			}
		})
	}
}
