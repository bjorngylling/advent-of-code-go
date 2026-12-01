package main

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

type elem struct {
	id    string
	count int
}

func solve(input string) (string, string) {
	l := []elem{}
	for _, id := range strings.Fields(input) {
		idx := slices.IndexFunc(l, func(e elem) bool {
			return e.id == id
		})
		if idx != -1 {
			l[idx].count += 1
		} else {
			l = append(l, elem{id: id, count: 1})
		}
	}

	slices.SortFunc(l, func(a, b elem) int {
		return cmp.Compare(b.count, a.count)
	})

	a, _ := strconv.Atoi(l[0].id)
	b, _ := strconv.Atoi(l[1].id)
	c, _ := strconv.Atoi(l[2].id)

	d, _ := strconv.Atoi(l[len(l)-1].id)
	e, _ := strconv.Atoi(l[len(l)-2].id)
	f, _ := strconv.Atoi(l[len(l)-3].id)

	return strconv.Itoa(a * b * c), strconv.Itoa(d * e * f)
}

func main() {
	start := time.Now()
	part1, part2 := solve(puzzle)
	elapsed := time.Since(start)

	fmt.Printf("Part 1: %s\nPart 2: %s\n", part1, part2)
	fmt.Printf("Program took %s", elapsed)
}
