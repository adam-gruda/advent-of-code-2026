// Command multiply 3 most (or least for second part) common id's from the list
package main

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

type entry struct {
	key   int
	count int
}

func main() {
	// data importing
	data, err := os.ReadFile("data.txt")
	if err != nil {
		panic(err)
	}

	// Process string input into list of ints
	lines := strings.Split(strings.TrimSpace(string(data)), "\n") // split by "\n" sign, TrimSpace removes whitespace
	numbers := make([]int, 0, len(lines))

	// take each number, convert to int and add to list
	for _, line := range lines {
		number, err := strconv.Atoi(strings.TrimSpace(line)) // strconv.Atoi converts string into int
		if err != nil {
			panic(err)
		}

		numbers = append(numbers, number) // adds to first param a seecond param
	}

	idMap := make(map[int]int)

	for _, number := range numbers {
		idMap[number]++
		// left old inoptimal approach for an example
		// _, exists := idMap[numbers[index]]
		// if exists {
		// 	idMap[numbers[index]]++
		// } else {
		// 	idMap[numbers[index]] = 1
		// }
	}

	var entries []entry

	for key, count := range idMap {
		entries = append(entries, entry{key, count})
	}

	sort.Slice(entries, func(i, j int) bool {
		return entries[i].count < entries[j].count // change to > for largest and keep < for least
	})

	top := 3
	if top > len(entries) {
		top = len(entries)
	}

	// increment just top (3) times, starting with the largest values
	total := 1
	for _, item := range entries[:top] {
		multiply := item.key
		total = total * multiply
	}

	fmt.Println(total)
}
