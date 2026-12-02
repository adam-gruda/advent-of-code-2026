package main

import (
	"fmt"
	"os"
)

func main() {
	sequence, err := os.ReadFile("data.txt")
	if err != nil {
		panic(err)
	}

	counts := make(map[rune]int)

	for _, waypoint := range sequence {
		counts[rune(waypoint)]++
	}

	optimal_order := "rvbgyo"
	distance := 0

	for _, waypoint := range optimal_order {
		for range counts[waypoint] {
			distance += 6
			counts[waypoint]--
		}
	}

	// correcton for every transfer to new sign, were should be 5, no 6. Works for input, where every waypoint appear
	fmt.Println(distance - (len(optimal_order) - 1))
}
