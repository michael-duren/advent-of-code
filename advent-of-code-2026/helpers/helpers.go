package helpers

import (
	"bufio"
	"fmt"
	"os"
)

func FileToLines(path string) ([]string, error) {
	if _, err := os.Stat(path); err != nil {
		return nil, fmt.Errorf("could not find path: %s, %w", path, err)
	}

	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("could not open file: %s, %w", path, err)
	}

	defer f.Close()
	r := bufio.NewScanner(f)

	lines := []string{}
	for r.Scan() {
		lines = append(lines, r.Text())
	}

	if err := r.Err(); err != nil {
		return lines, err
	}

	return lines, nil
}

type PuzzleInputs struct {
	Input     []string
	Puzzle    []string
	InputErr  error
	PuzzleErr error
}

func ParsePuzzleInput() PuzzleInputs {
	input, inputErr := FileToLines("./input.txt")
	puzzle, puzzleErr := FileToLines("./pinput.txt")

	return PuzzleInputs{
		Input:     input,
		Puzzle:    puzzle,
		InputErr:  inputErr,
		PuzzleErr: puzzleErr,
	}
}
