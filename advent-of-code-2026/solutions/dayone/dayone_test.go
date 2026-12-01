package dayone

import (
	"testing"

	"github.com/michael-duren/advent-of-code/advent-of-code-2026/helpers"
)

func init() {
	inputs := helpers.ParsePuzzleInput()
	if inputs.InputErr != nil {
		panic(inputs.InputErr)
	}
	if inputs.PuzzleErr != nil {
		panic(inputs.PuzzleErr)
	}

	givenInput = inputs.Input
	pinput = inputs.Puzzle
}

var givenInput []string
var pinput []string

func TestDayOnePartA(t *testing.T) {
	t.Run("part a given input", func(tt *testing.T) {
		const want = 186276

		if got, err := PartA(givenInput); got != want {
			if err != nil {
				tt.Fatalf("got error: %s", err)
			}
			tt.Fatalf("got: %d, wanted: %d", got, want)
		}
	})

	t.Run("part a given puzzle input", func(tt *testing.T) {
		const want = 65837772

		if got, err := PartA(pinput); got != want {
			if err != nil {
				tt.Fatalf("got error: %s", err)
			}
			tt.Fatalf("got: %d, wanted: %d", got, want)
		}
	})
}

func TestDayOnePartB(t *testing.T) {
	t.Run("part a given input", func(tt *testing.T) {
		const want = 193050

		if got, err := PartB(givenInput); got != want {
			if err != nil {
				tt.Fatalf("got error: %s", err)
			}
			tt.Fatalf("got: %d, wanted: %d", got, want)
		}
	})

	t.Run("part a given puzzle input", func(tt *testing.T) {
		const want = 49776384

		if got, err := PartB(pinput); got != want {
			if err != nil {
				tt.Fatalf("got error: %s", err)
			}
			tt.Fatalf("got: %d, wanted: %d", got, want)
		}
	})
}
