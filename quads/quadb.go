package piscine

import (
	"fmt"
)

func QuadB(x, y int) {
	// Checking if x and y are positive
	if x > 0 && y > 0 {
		// Loop for each row (height)
		for i := 0; i < y; i++ {

			// Print the top row (first row)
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
			} else if i == y-1 { // Print the bottom row (last row)
				for j := 0; j < x; j++ {
					if j == 0 {
						fmt.Print("\\")
					} else if j == x-1 {
						fmt.Print("/")
					} else {
						fmt.Print("*")
					}
				}
			} else { // Print the middle rows
				for j := 0; j < x; j++ {
					if j == 0 || j == x-1 {
						fmt.Print("*")
					} else {
						fmt.Print(" ")
					}
				}
			}

			// Move to the next line after each row is printed
			fmt.Println()
		}
	} else {
		// If x or y is not positive, do nothing
		return
	}
}
