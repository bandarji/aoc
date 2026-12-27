package adventofcode

import (
	"testing"
)

const y18d03TestInput1 string = `#1 @ 1,3: 4x4
#2 @ 3,1: 4x4
#3 @ 5,5: 2x2`

const y18d03ClaimInput string = "#123 @ 3,2: 5x4"

func Test_y18d03(t *testing.T) {
	type args struct {
		input string
		part  int
	}
	tests := []struct {
		name       string
		args       args
		wantAnswer int
	}{
		{name: "Test 1", args: args{input: y18d03TestInput1, part: 1}, wantAnswer: 4},
		{name: "Test 2", args: args{input: y18d03TestInput1, part: 2}, wantAnswer: 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if gotAnswer := y18d03(tt.args.input, tt.args.part); gotAnswer != tt.wantAnswer {
				t.Errorf("y18d03() = %v, want %v", gotAnswer, tt.wantAnswer)
			}
		})
	}
}

func Test_y18d03ParseInputLine(t *testing.T) {
	type args struct {
		s string
	}
	tests := []struct {
		name        string
		args        args
		wantClaimID int
		wantR       int
		wantC       int
		wantW       int
		wantH       int
	}{
		{name: "Test 1", args: args{s: y18d03ClaimInput}, wantClaimID: 123, wantR: 3, wantC: 2, wantW: 5, wantH: 4},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotClaimID, gotR, gotC, gotW, gotH := y18d03ParseInputLine(tt.args.s)
			if gotClaimID != tt.wantClaimID {
				t.Errorf("y18d03ParseInputLine() gotClaimID = %v, want %v", gotClaimID, tt.wantClaimID)
			}
			if gotR != tt.wantR {
				t.Errorf("y18d03ParseInputLine() gotR = %v, want %v", gotR, tt.wantR)
			}
			if gotC != tt.wantC {
				t.Errorf("y18d03ParseInputLine() gotC = %v, want %v", gotC, tt.wantC)
			}
			if gotW != tt.wantW {
				t.Errorf("y18d03ParseInputLine() gotW = %v, want %v", gotW, tt.wantW)
			}
			if gotH != tt.wantH {
				t.Errorf("y18d03ParseInputLine() gotH = %v, want %v", gotH, tt.wantH)
			}
		})
	}
}
