package daytwo

var lookup = map[byte]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func PartA(inst string) int {
	var rv int

	prev := int(0)
	for i := 0; i < len(inst); i++ {
		next := lookup[inst[i]]
		if next == prev {
			rv += len(lookup)
		} else if next < prev {
			rv += len(lookup) - prev + next
		} else {
			rv += next - prev
		}
		prev = next
	}

	return rv
}

func PartB(inst string) int {
	loss := 0
	for i := range inst {
		loss = max(loss, (len(lookup)-lookup[inst[i]])%len(lookup))
	}

	return len(inst)*len(lookup) - loss
}
