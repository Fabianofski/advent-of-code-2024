package lib

import (
	"os"
	"strconv"
	"strings"
)

func ReadInput(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	return strings.TrimRight(string(data), "\n")
}

func ReadLines(path string) []string {
	return strings.Split(ReadInput(path), "\n")
}

func ReadInts(path string) []int {
	lines := ReadLines(path)
	nums := make([]int, 0, len(lines))
	for _, l := range lines {
		n, err := strconv.Atoi(strings.TrimSpace(l))
		if err != nil {
			panic(err)
		}
		nums = append(nums, n)
	}
	return nums
}

func ReadGrid(path string) [][]rune {
	lines := ReadLines(path)
	grid := make([][]rune, len(lines))
	for i, l := range lines {
		grid[i] = []rune(l)
	}
	return grid
}

func ReadGridMap(path string, char rune) ([]Position, map[Position]rune) {
	lines := ReadLines(path)
	gridmap := make(map[Position]rune, len(lines))
	slice := make([]Position, 0)
	for y, l := range lines {
		for x, c := range l {
			if c != char {
				continue
			}
			pos := Position{X: y, Y: x}
			gridmap[pos] = char
			slice = append(slice, pos)
		}
	}
	return slice, gridmap
}

func ReadParagraphs(path string) []string {
	return strings.Split(ReadInput(path), "\n\n")
}
