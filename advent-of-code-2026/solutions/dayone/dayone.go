package dayone

import (
	"maps"
	"slices"
	"sort"
	"strconv"
	"strings"
)

func PartA(s []string) (int64, error) {
	m := make(map[int64]int64)
	for _, l := range s {
		d, err := strconv.ParseInt(strings.TrimSpace(l), 10, 64)
		if err != nil {
			return 0, err
		}
		m[d]++
	}
	keys := slices.Collect(maps.Keys(m))
	sort.Slice(keys, func(i, j int) bool {
		return m[keys[i]] > m[keys[j]]
	})

	var rv int64 = 1
	for i := range 3 {
		rv *= keys[i]
	}
	return rv, nil
}

func PartB(s []string) (int64, error) {
	m := make(map[int64]int64)
	for _, l := range s {
		d, err := strconv.ParseInt(strings.TrimSpace(l), 10, 64)
		if err != nil {
			return 0, err
		}
		m[d]++
	}
	keys := slices.Collect(maps.Keys(m))
	sort.Slice(keys, func(i, j int) bool {
		return m[keys[i]] < m[keys[j]]
	})

	var rv int64 = 1
	for i := range 3 {
		rv *= keys[i]
	}
	return rv, nil
}
