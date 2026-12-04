package main

import (
	"fmt"

	"f4b1.com/advent-of-code/lib"
)

func checkBarcode(code string) int {
	for length := range code {

		modulo := make(map[int]rune)
		correct := true

		for i, c := range code {
			index := i % (length + 1)
			current, ok := modulo[index]
			if ok && current != c && c != '?' && current != '?' {
				correct = false
				break
			} else {
				modulo[index] = c
			}
		}

		if correct {
			return length + 1
		}
	}
	return len(code)
}

func main() {
	barcodes := lib.ReadLines("inputs/2026_day4.txt")
	long_barcode := ""
	part1 := 0

	for _, code := range barcodes {
		long_barcode += code
		part1 += checkBarcode(code)
	}

	fmt.Println("Part1: ")
	fmt.Println(part1)

	part2 := checkBarcode(long_barcode)
	fmt.Println("Part2: ")
	fmt.Println(part2)
}
