package main

import (
	"fmt"

	"f4b1.com/advent-of-code/lib"
)

func barcode_correct(code string, instructions string) bool {
	if len(instructions) == 0 {
		return false
	}

	for i := range code {
		color := code[i]
		instruction := instructions[i%len(instructions)]
		if color != '?' && color != instruction {
			return false
		}
	}
	return true
}

type CodeColor struct {
	path  string
	color rune
}

func check_instructions_bfs(code string) int {
	fmt.Println(code)
	nodes := make([]CodeColor, 1)
	nodes[0] = CodeColor{}

	for layer := range code {
		colors := make(map[rune]bool)
		for _, color := range code[layer:] {
			if color == '?' {
				continue
			}
			colors[color] = true
		}
		fmt.Println(layer)

		next := code[layer]
		next_nodes := make([]CodeColor, 0)
		for _, c := range nodes {
			if barcode_correct(code, c.path) {
				return layer
			}

			if next == '?' {
				if len(colors) != 0 {
					for color := range colors {
						next_nodes = append(next_nodes, CodeColor{path: c.path + string(color), color: color})
					}
				} else {
					next_nodes = append(next_nodes, CodeColor{path: c.path + string('r'), color: 'r'})
				}
			} else {
				next_nodes = append(next_nodes, CodeColor{path: c.path + string(next), color: rune(next)})
			}
		}
		nodes = next_nodes
	}

	return len(code)
}

func main() {
	barcodes := lib.ReadLines("inputs/2026_day4_test.txt")
	long_barcode := ""
	part1 := 0

	for _, code := range barcodes {
		long_barcode += code
		fmt.Println(code)
		part1 += check_instructions_bfs(code)
	}

	fmt.Println("Part1: ")
	fmt.Println(part1)
	fmt.Println("\n\n")

	part2 := check_instructions_bfs(long_barcode)
	fmt.Println("Part2: ")
	fmt.Println(part2)
}
