package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	data, err := os.ReadFile("data.txt")
	if err != nil {
		panic(err)
	}

	var grid [][]rune

	lines := strings.Split(strings.TrimSpace(string(data)), "\n")

	for _, line := range lines {
		grid = append(grid, []rune(line))

	}
	counter := 0

	for rowIndex, row := range grid {
		for colIndex, value := range row {
			if value == '#' { // check topLeft corner of square, check other angles
				for size := 1; rowIndex+size < len(grid) && colIndex+size < len(row); size++ {
					topRight := grid[rowIndex][colIndex+size]
					bottomLeft := grid[rowIndex+size][colIndex]
					bottomRight := grid[rowIndex+size][colIndex+size]

					if topRight == value && bottomLeft == value && bottomRight == value {
						counter++
					}
				}

			}
		}
	}
	fmt.Println(counter)
}
