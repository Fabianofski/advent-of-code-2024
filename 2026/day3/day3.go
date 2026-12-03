package main

import (
	"fmt"

	"f4b1.com/advent-of-code/lib"
)

func abs(v int) int {
	if v <= 0 {
		return -v
	}
	return v
}

func main() {
	trees, treeMap := lib.ReadGridMap("inputs/2026_day3.txt", '#')
	part1 := 0
	part2 := 0

	for i, tree := range trees {
		checked := make(map[lib.Position]bool)
		for _, oTree := range trees[i+1:] {
			oY := oTree.Y - tree.Y
			oX := oTree.X - tree.X

			trPos := lib.Position{X: tree.X + abs(oY), Y: tree.Y}
			brPos := lib.Position{X: oTree.X + abs(oY), Y: oTree.Y}
			if oY > 0 {
				trPos.Y -= oX
				brPos.Y -= oX
			} else {
				trPos.Y += oX
				brPos.Y += oX
			}

			_, trTree := treeMap[trPos]
			_, brTree := treeMap[brPos]
			_, trChecked := checked[trPos]
			_, brChecked := checked[brPos]

			if brChecked || trChecked {
				continue
			}

			if trTree && brTree {
				part2 += 1
				checked[oTree] = true
				if oX == 0 {
					part1 += 1
				}
			}
		}
	}

	fmt.Println("Part1: ")
	fmt.Println(part1)

	fmt.Println("Part2: ")
	fmt.Println(part2)
}
