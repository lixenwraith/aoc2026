package day1

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"aoc2026/plugin"
)

const id = 1

func init() {
	if err := plugin.Register(id, Run); err != nil {
		panic(fmt.Errorf("failed to register plugin: %w", err))
	}
}

type entry struct {
	key   int
	value int
}

const topEntries = 3

func Run(part int, input string) (output string, err error) {
	idList := strings.Fields(input)
	idCount := len(idList)
	idMap := make(map[int]int, idCount)
	entries := make([]entry, 0, idCount)

	for i := range idList {
		k, _ := strconv.Atoi(idList[i])
		idMap[k]++
	}

	for k, v := range idMap {
		entries = append(entries, entry{
			key:   k,
			value: v,
		})
	}

	if part != 2 {
		slices.SortStableFunc(entries, func(a, b entry) int {
			return cmp.Compare(b.value, a.value)
		})
	} else {
		slices.SortStableFunc(entries, func(a, b entry) int {
			return cmp.Compare(a.value, b.value)
		})
	}

	result := 1
	for i := range topEntries {
		result *= entries[i].key
	}

	return strconv.Itoa(result), nil
}
