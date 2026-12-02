package daytwo

var lookup = map[byte]int64{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func PartA(inst string) int64 {
	var rv int64

	prev := int64(0)
	for i := 0; i < len(inst); i++ {
		next := lookup[inst[i]]
		if next == prev {
			rv += int64(len(lookup))
		} else if next < prev {
			rv += int64(len(lookup)) - prev + next
		} else {
			rv += next - prev
		}
		prev = next
	}

	return rv
}

func PartB(inst string) int64 {
	var rv int64

	counts := map[int64]int64{}

	for i := range inst {
		counts[lookup[inst[i]]]++
	}

	curr := int64(0)
	for range inst {
		chosen := curr
		for {
			if v, ok := counts[chosen]; ok && v > 0 {
				counts[chosen]--
				break
			}
			if chosen == 0 {
				chosen = 5
			} else {
				chosen--
			}
		}
		if chosen == curr {
			rv += int64(len(lookup))
		} else if chosen < curr {
			rv += int64(len(lookup)) - curr + chosen
		} else {
			rv += chosen - curr
		}
		curr = chosen
	}

	return rv
}
