package daythree

type coords struct {
	row, col int
}

func (c coords) canStart(rows, cols int) bool {
	return c.col < cols-1 && c.row < rows-1
}

func newCoords(row, col int) coords {
	return coords{
		row: row,
		col: col,
	}
}

func (c coords) collectSqrs(m map[coords]bool, cols int) int {
	var sqrs int
	for col := c.col + 1; col < cols; col++ {
		dist := col - c.col
		if m[newCoords(c.row, c.col+dist)] && m[newCoords(c.row+dist, c.col)] && m[newCoords(c.row+dist, c.col+dist)] {
			sqrs++
		}
	}
	return sqrs
}

func PartA(forrestStrs []string) int {
	forrestMap := map[coords]bool{}

	ROWS, COLS := len(forrestStrs), len(forrestStrs[0])

	for row := range ROWS {
		for col := range COLS {
			if forrestStrs[row][col] == '#' {
				forrestMap[newCoords(row, col)] = true
			}
		}
	}

	sqrs := 0
	for c := range forrestMap {
		if !c.canStart(ROWS, COLS) {
			continue
		}

		sqrs += c.collectSqrs(forrestMap, COLS)
	}

	return sqrs
}
