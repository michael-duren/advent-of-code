package daythree

func at(grid []string, r, c int) bool {
	return r >= 0 && r < len(grid) && c >= 0 && c < len(grid[r]) && grid[r][c] == '#'
}

func countSquares(grid []string, maxDr int) int {
	sqrs := 0
	for r := range grid {
		for c := range grid[r] {
			if !at(grid, r, c) {
				continue
			}
			for dr := 0; dr <= maxDr; dr++ {
				for dc := 1; c+dc < len(grid[r]); dc++ {
					if at(grid, r+dr, c+dc) &&
						at(grid, r+dr+dc, c+dc-dr) &&
						at(grid, r+dc, c-dr) {
						sqrs++
					}
				}
			}
		}
	}
	return sqrs
}

func PartA(grid []string) int {
	return countSquares(grid, 0)
}

func PartB(grid []string) int {
	return countSquares(grid, len(grid))
}
