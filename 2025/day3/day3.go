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
	data, err := os.ReadFile("../inputs/day3.txt")
	check(err)
	str := string(data)
	lines := strings.Split(str, "\r\n")
	total := 0
	for _, line := range lines {
		lineLength := len(line)
		var firstDigitIndex int
		var secondDigitIndex int
		var firstDigit int
		var secondDigit int
		for x := 9; x > 0; x-- {
			digitToFind := strconv.Itoa(x)
			firstDigitIndex = strings.Index(line, digitToFind)
			if firstDigitIndex != -1 && firstDigitIndex < lineLength-1 {
				//fmt.Printf("First occurrence of '%s' is at index %d\n", digitToFind, firstDigitIndex)
				firstDigit = x
				break
			} else {
				//fmt.Printf("'%s' not found in the string.\n", digitToFind)
			}
		}
		subString := line[firstDigitIndex+1:]
		for x := 9; x > 0; x-- {
			digitToFind := strconv.Itoa(x)
			secondDigitIndex = strings.Index(subString, digitToFind)
			if secondDigitIndex != -1 {
				secondDigit = x
				break
			}
		}
		jolt := firstDigit*10 + secondDigit
		fmt.Println(jolt)
		total += jolt
	}
	fmt.Println(int(total)) //17535 correct
}
