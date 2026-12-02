package main

import (
	"fmt"

	"f4b1.com/advent-of-code/lib"
)

func nextPositionOfColor(color rune, position int) int {
	colorCycle := []rune("roygbv")
	for {
		position += 1
		if colorCycle[position%len(colorCycle)] == color {
			return position
		}
	}
}

func main() {
	program := lib.ReadInput("inputs/2026_day2.txt")
	remainingByColor := make(map[rune]int)

	positionPart1 := 0
	for _, color := range program {
		positionPart1 = nextPositionOfColor(color, positionPart1)
		remainingByColor[color] += 1
	}

	positionPart2 := 0
	for range len(program) {
		farthestColor := 'r'
		farthestPosition := positionPart2
		for color, remaining := range remainingByColor {
			if remaining <= 0 {
				continue
			}
			candidatePosition := nextPositionOfColor(color, positionPart2)
			if candidatePosition > farthestPosition {
				farthestPosition = candidatePosition
				farthestColor = color
			}
		}
		remainingByColor[farthestColor] -= 1
		positionPart2 = farthestPosition
	}

	fmt.Println("Part1: ")
	fmt.Println(positionPart1)

	fmt.Println("Part2: ")
	fmt.Println(positionPart2)
}
