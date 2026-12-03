package daythree

import (
	"testing"

	"github.com/michael-duren/advent-of-code/advent-of-code-2026/helpers"
)

func TestPartA(t *testing.T) {
	input := helpers.ParsePuzzleInput()
	tests := []struct {
		name string
		m    []string
		want int
	}{
		{
			name: "one square at map ends",
			m: []string{
				"#...#",
				".....",
				".....",
				".....",
				"#...#",
			},
			want: 1,
		},
		{
			name: "one square offset",
			m: []string{
				".#..#",
				".....",
				".....",
				".#..#",
				".....",
			},
			want: 1,
		},
		{
			name: "one small square in middle",
			m: []string{
				".....",
				".....",
				".##..",
				".##..",
				".....",
			},
			want: 1,
		},
		{
			name: "one square among noise",
			m: []string{
				"#.###",
				".##.#",
				"##.##",
				".#.#.",
				".##.#",
			},
			want: 1,
		},
		{
			name: "two squares nested 4x4",
			m: []string{
				"#..#",
				".##.",
				".##.",
				"#..#",
			},
			want: 2,
		},
		{
			name: "two squares sharing corner",
			m: []string{
				"#...#",
				".....",
				"..#.#",
				".....",
				"#.#.#",
			},
			want: 2,
		},
		{
			name: "two squares 7x7",
			m: []string{
				"#...#..",
				".......",
				"..#...#",
				".......",
				"#...#..",
				".......",
				"..#...#",
			},
			want: 2,
		},
		{
			name: "two small squares",
			m: []string{
				".##..",
				".##.#",
				".....",
				"#.##.",
				"..##.",
			},
			want: 2,
		},
		{
			name: "four small and one large",
			m: []string{
				"#.#.#",
				".....",
				"#.#.#",
				".....",
				"#.#.#",
			},
			want: 5,
		},
		{
			name: "full grid",
			m: []string{
				"#####",
				"#####",
				"#####",
				"#####",
				"#####",
			},
			want: 30,
		},
		{
			name: "puzzle input",
			m:    input.Puzzle,
			want: 331,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := PartA(tt.m)
			if got != tt.want {
				t.Errorf("PartA() = %v, want %v", got, tt.want)
			}
		})
	}
}
