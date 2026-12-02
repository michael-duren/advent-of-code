package daytwo

import (
	"strings"
	"testing"

	"github.com/michael-duren/advent-of-code/advent-of-code-2026/helpers"
)

func TestPartA(t *testing.T) {
	input := helpers.ParsePuzzleInput()

	tests := []struct {
		name string
		inst string
		want int64
	}{
		{
			name: "example1",
			inst: "roygbv",
			want: 11,
		},
		{
			name: "example2",
			inst: "vbgyor",
			want: 30,
		},
		{
			name: "example3",
			inst: "vvvvvv",
			want: 35,
		},
		{
			name: "puzzleinput",
			inst: strings.Join(input.Puzzle, ""),
			want: 3585,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := PartA(tt.inst)
			if got != tt.want {
				t.Errorf("PartA() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPartB(t *testing.T) {
	input := helpers.ParsePuzzleInput()

	tests := []struct {
		name string
		inst string
		want int64
	}{
		{
			name: "example1",
			inst: "vrvbvg",
			want: 33,
		},
		{
			name: "example2",
			inst: "groovyyoyo",
			want: 55,
		},
		{
			name: "example3",
			inst: "roygbvroygbvroygbv",
			want: 103,
		},
		{
			name: "puzzleinput",
			inst: strings.Join(input.Puzzle, ""),
			want: 5977,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := PartB(tt.inst)
			if got != tt.want {
				t.Errorf("PartB() = %v, want %v", got, tt.want)
			}
		})
	}
}
