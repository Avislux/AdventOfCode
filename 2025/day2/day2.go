package main

import (
	"fmt"
	"os"
	"regexp"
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
	data, err := os.ReadFile("../inputs/day2ex.txt")
	check(err)
	str := string(data)
	rangesString := strings.Split(str, ",")
	total := 0
	r, e := regexp.Compile(`^([0-9]+)\1+$`) //WTF GO DOESNT HAVE BACKREFERENCES
	check(e)
	for _, rangeString := range rangesString {
		minMaxString := strings.Split(rangeString, "-")
		min, e := strconv.Atoi(minMaxString[0])
		check(e)
		max, e := strconv.Atoi(minMaxString[1])
		check(e)
		minDigits := len(minMaxString[0])
		// maxDigits := len(minMaxString[1])
		firstHalf := false
		if firstHalf {

			splitIndex := minDigits / 2
			minFirstHalf, _ := strconv.Atoi(minMaxString[0][:splitIndex])
			minSecondHalf, _ := strconv.Atoi(minMaxString[0][splitIndex:])
			lower := minFirstHalf
			if minSecondHalf < minFirstHalf {
				lower = minSecondHalf
			}
			lowerString := strconv.Itoa(lower)
			numberString := lowerString + lowerString
			number, _ := strconv.Atoi(numberString)
			for number <= max {
				if number >= min && number <= max {
					total += number
					fmt.Println(splitIndex, lower, int(number))
				}
				lower++
				lowerString = strconv.Itoa(lower)
				numberString = lowerString + lowerString
				number, _ = strconv.Atoi(numberString)
			}

			fmt.Println("minmax", int(min), int(max))
		}
		for i := min; i <= max; i++ {
			numString := strconv.Itoa(i)
			regexResult := r.MatchString(numString)
			fmt.Println(numString, regexResult)
		}

	}
	fmt.Println(int(total))
}
