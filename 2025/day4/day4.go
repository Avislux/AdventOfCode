package main

import (
	"fmt"
	"os"
	"strings"
)

func check(e error) {
	if e != nil {
		fmt.Println(e)
		panic(e)
	}
}
func main() {
	data, err := os.ReadFile("../inputs/day4.txt")
	check(err)
	rows := [][]string{}
	rollsToRemove := [][]int{}
	str := string(data)
	lines := strings.Split(str, "\r\n")
	total := 0

	for _, line := range lines {

		chars := strings.Split(line, "")
		rows = append(rows, chars)

	}
	for yindex, row := range rows {
		for xindex, char := range row {
			adjacentCount := 0
			if char == "@" {
				if xindex+1 < len(row) && row[xindex+1] == "@" {
					adjacentCount++
				}
				if xindex-1 >= 0 && row[xindex-1] == "@" {
					adjacentCount++
				}
				if yindex+1 < len(rows) && rows[yindex+1][xindex] == "@" {
					adjacentCount++
				}
				if yindex-1 >= 0 && rows[yindex-1][xindex] == "@" {
					adjacentCount++
				}

				if xindex+1 < len(row) && yindex+1 < len(rows) && rows[yindex+1][xindex+1] == "@" {
					adjacentCount++
				}
				if xindex-1 >= 0 && yindex+1 < len(rows) && rows[yindex+1][xindex-1] == "@" {
					adjacentCount++
				}
				if xindex-1 >= 0 && yindex-1 >= 0 && rows[yindex-1][xindex-1] == "@" {
					adjacentCount++
				}
				if xindex+1 < len(row) && yindex-1 >= 0 && rows[yindex-1][xindex+1] == "@" {
					adjacentCount++
				}
				if yindex == 1 {
					//fmt.Println("count", xindex, adjacentCount)
				}
				if adjacentCount < 4 {
					//fmt.Println(xindex, yindex)
					total++
					rollCoordinate := []int{yindex, xindex}
					rollsToRemove = append(rollsToRemove, rollCoordinate)
				}

			}
		}
	}

	fmt.Println(total)
	//fmt.Println(rollsToRemove)
	//part 1 1537
}
