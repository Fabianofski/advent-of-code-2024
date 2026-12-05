package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"f4b1.com/advent-of-code/lib"
)

func calcButton(sum int, button string) int {
	re := regexp.MustCompile("[0-9]+")
	nums := re.FindAllString(button, -1)
	sumStr := strconv.Itoa(sum)
	newSum := ""
	if button == "[bksp]" {
		newSum = sumStr[:len(sumStr)-1]
	} else if button == "[oct]" {
		newSum = strconv.FormatInt(int64(sum), 8)
	} else if strings.Contains(button, "*") {
		num, _ := strconv.Atoi(nums[0])
		return sum * num
	} else if strings.Contains(button, "/") {
		num, _ := strconv.Atoi(nums[0])
		return sum / num
	} else if strings.Contains(button, "->") {
		newSum = strings.ReplaceAll(sumStr, nums[0], nums[1])
	} else {
		newSum = sumStr + nums[0]
	}
	newSumInt, _ := strconv.Atoi(newSum)
	return newSumInt
}

func pressButton(buttons []string, solutions map[int]bool, sum int, presses int, maxPresses int) {
	if presses == maxPresses {
		return
	}

	for _, button := range buttons {
		result := calcButton(sum, button)
		resultStr := strconv.Itoa(result)
		if len(resultStr) > 4 {
			continue
		}
		explored := solutions[result]
		if explored && maxPresses == -1 {
			continue
		}
		solutions[result] = true
		pressButton(buttons, solutions, result, presses+1, maxPresses)
	}
}

func calcSolutions(buttons []string, maxPresses int) int {
	sum := 0
	solutions := make(map[int]bool)
	pressButton(buttons, solutions, 0, 0, maxPresses)
	for solution := range solutions {
		sum += solution
	}
	return sum
}

func main() {
	buttons := strings.Split(lib.ReadInput("inputs/2026_day5.txt"), " ")
	part1 := calcSolutions(buttons, 3)

	fmt.Println("Part1: ")
	fmt.Println(part1)

	part2 := calcSolutions(buttons, -1)

	fmt.Println("Part2: ")
	fmt.Println(part2)
}
