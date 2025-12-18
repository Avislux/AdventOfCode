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
	data, err := os.ReadFile("../inputs/day6.txt")
	check(err)
	str := string(data)
	lines := strings.Split(str, "\r\n")
	total := 0
	elements := [][]string{}
	for _, line := range lines {
		lineElements := strings.Fields(line)
		elements = append(elements, lineElements)
	}
	row := elements[0]
	for index, number := range row {

		operation := elements[4][index]
		lineTotal := 0
		number1, _ := strconv.Atoi(number)
		number2, _ := strconv.Atoi(elements[1][index])
		number3, _ := strconv.Atoi(elements[2][index])
		number4, _ := strconv.Atoi(elements[3][index])
		fmt.Println(index, number1, number2, number3, operation)
		if operation == "+" {
			lineTotal = number1 + number2 + number3 + number4
		} else if operation == "*" {
			lineTotal = number1 * number2 * number3 * number4
		}
		//fmt.Println(lineTotal)
		total += lineTotal
	}
	//fmt.Println(elements)
	fmt.Println(total) //6169101504608
}
