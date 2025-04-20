package piscine

import (
	"fmt"
)

// Write a function QuadB that prints a valid rectangle of width x and of height y.

// The function must draw the rectangles as in the examples.

// If x and y are positive numbers, the program should print the rectangles as seen in the examples, otherwise, the function should print nothing.

// $ go run .
// /***\
// *   *
// \***/
// $

func QuadB(x, y int) {
	// checking if x and y are positive
	if x > 0 || y > 0 {

		// for loop for the rows(height)
		for i := 0; i < y; i++ {

			// top
			if i == 0 {
				for j := 0; j < x; j++ {
					if j == 0 {
						fmt.Print("/")
					} else if j == x-1 {
						fmt.Print("\\")
					} else {
						fmt.Print("*")
					}
				}
				//bottom
			} else if i == y-1 {
				for j := 0; j < x; j++ {
					if j == x-1 {
						fmt.Print("\\")
					} else if j == 0 {
						fmt.Print("/")
					} else {
						fmt.Print("*")
					}
				}
				// middle portion: sides and center space
			} else {
				for k := 0; k < x; k++ {
					if k == 0 || k == x-1 {
						fmt.Print("*")
					} else {
						fmt.Print(" ")
					}
				}
			}

			fmt.Println()
		}

	} else {
		// prints nothing for invalid values
		return
	}
}
