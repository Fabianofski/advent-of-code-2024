package main

import (
	"fmt"
	"sort"

	"f4b1.com/advent-of-code/lib"
)

func main() {
	nums := lib.ReadInts("inputs/2026_day1.txt")
	num_count_map := make(map[int]int)
	for _, i := range nums {
		num_count_map[i] += 1
	}

	keys := make([]int, 0, len(num_count_map))
	for key := range num_count_map {
		keys = append(keys, key)
	}

	sort.SliceStable(keys, func(i, j int) bool {
		return num_count_map[keys[i]] > num_count_map[keys[j]]
	})
	fmt.Println("Part1: ")
	fmt.Println(keys[:3])
	fmt.Println(keys[0] * keys[1] * keys[2])

	fmt.Println("Part2: ")
	l := len(keys)
	fmt.Println(keys[l-3:])
	fmt.Println(keys[l-1] * keys[l-2] * keys[l-3])
}
