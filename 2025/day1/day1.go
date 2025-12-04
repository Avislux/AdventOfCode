package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func check(e error) {
	if e != nil {
		fmt.Println(e)
		panic(e)
	}
}
func main() {
	data, err := os.ReadFile("inputs/day1.txt")
	check(err)
	str := string(data)
	lines := strings.Split(str, "\r\n")
	total := 0
	pointer := 50
	fullRotations := 0
	totalFullRotations := 0
	outOfRange := 0
	countOutOfRange := true
	for _, line := range lines {
		direction := line[:1]
		digits := line[1:]
		countOutOfRange = pointer != 0
		if direction == "L" {
			digits, e := strconv.Atoi(digits)
			check(e)
			fullRotations = digits / 100
			digits = digits % 100
			pointer -= digits
		} else if direction == "R" {
			digits, e := strconv.Atoi(digits)
			check(e)
			fullRotations = digits / 100
			digits = digits % 100
			pointer += digits

		}
		totalFullRotations += fullRotations
		if pointer < 0 {
			pointer += 100
			if countOutOfRange {
				outOfRange += 1
			}

		} else if pointer > 99 {
			pointer -= 100
			if pointer > 0 && countOutOfRange {
				outOfRange += 1
			}

		}
		fmt.Println(direction, digits, pointer, outOfRange, fullRotations)
		if pointer == 0 {
			total += 1
		}
	}
	fmt.Println("total:", total) //1066 correct
	fmt.Println("fullRotations:", totalFullRotations)
	fmt.Println("outOfRange:", outOfRange)
	total += totalFullRotations
	total += outOfRange
	fmt.Println("part2:", total)
}

//5114 too low
//p2 7282 too high
// 6442 too high
// 6223 correct
