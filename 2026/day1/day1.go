package main

import (
	"cmp"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

func check(e error) {
	if e != nil {
		fmt.Println(e)
		panic(e)
	}
}

type entry struct {
	key   int
	value int
}

func main() {
	data, err := os.ReadFile("../inputs/day1.txt")
	check(err)
	str := string(data)
	lines := strings.Split(str, "\r\n")
	slices.Sort(lines)

	counts := make(map[int]int)
	for _, line := range lines {
		number, e := strconv.Atoi(line)
		check(e)
		counts[number]++

	}
	entries := make([]entry, 0, len(counts))
	for k, v := range counts {
		entries = append(entries, entry{k, v})
	}

	// 2. Sort by value (use cmp.Compare(b.value, a.value) for descending)
	slices.SortFunc(entries, func(a, b entry) int {
		return cmp.Compare(a.value, b.value)
	})

	// 3. Iterate over the sorted results
	for _, e := range entries {
		fmt.Printf("%d: %d\n", e.key, e.value)
	}
	fmt.Println(counts)
	//33,712,536 =456   ×   121   ×   611
	//849   ×   187   ×   248 = 39,373,224
}
