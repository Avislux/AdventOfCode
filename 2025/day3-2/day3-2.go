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
func getNextDigitIndex(substring string) int {
	fmt.Println("working on", substring)
	var digitIndex int
	stringLength := len(substring)
	for x := 9; x > 0; x-- {
		digitToFind := strconv.Itoa(x)
		digitIndex = strings.Index(substring, digitToFind)
		if digitIndex != -1 && digitIndex < stringLength-1 {
			fmt.Println("found", x, "at", digitIndex)
			return digitIndex

		}
	}
	return -1
}
func main() {
	data, err := os.ReadFile("../inputs/day3ex.txt")
	check(err)
	str := string(data)
	lines := strings.Split(str, "\r\n")
	total := 0

	splitIndex := 0 //take the entire line
	//idea doesn't work index on substring don't line up lol
	// new idea, split, sort find biggest numbers, unsort
	// v2 Find number, save index, find number skipping that index
	for _, line := range lines {
		subString := line
		digitIndexes := []int{}
		for range 12 {

			digitIndex := getNextDigitIndex(subString)
			digitIndexes = append(digitIndexes, digitIndex)
			fmt.Println(digitIndexes)
			splitIndex = digitIndex + 1
			oldSubstring := subString
			subString = subString[splitIndex:]
			fmt.Println(oldSubstring, "split at", splitIndex, "is", subString)
		}
		if len(digitIndexes) != 12 {
			fmt.Println(digitIndexes)
			panic("Wrong length")
		}
		var numberString string
		for _, index := range digitIndexes {
			numberString += string(line[index])
		}
		jolt, e := strconv.Atoi(numberString)
		check(e)

		fmt.Println(jolt)
		total += jolt
	}
	fmt.Println(int(total)) //17535 correct
}
