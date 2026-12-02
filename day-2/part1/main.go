package main

// waypoints of robot, starts at red:
// r - red
// o - orange
// y - yellow
// g - green
// b - blue
// v - violet
// waypoints are in sequence [r,o,y,g,b,v] and single transfer from neighboor waupoints are equal 1. Robot can go
// further and if it goes for eg. from red to red, the distance is 6.

import (
	"fmt"
	"os"
	"slices"
)

func main() {
	waypoints := []string{"r", "o", "y", "g", "b", "v"}
	distance := 0
	position := "r"

	data, err := os.ReadFile("data.txt")
	if err != nil {
		panic(err)
	}

	for _, waypoint := range data {
		a := slices.Index(waypoints, position)
		b := slices.Index(waypoints, string(waypoint))

		fmt.Println(distance, "+", calc_distance(a, b, waypoints), "waypoints", "=", distance, waypoints, string(waypoint))

		distance = distance + calc_distance(a, b, waypoints)
		position = string(waypoint)
	}

	fmt.Println(distance)

}

func calc_distance(a, b int, waypoints []string) int {
	difference := b - a
	if difference < 0 {
		difference = len(waypoints) + difference
	}
	if difference == 0 {
		return 6
	}
	return difference
}
