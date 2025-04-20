package piscine

import "fmt"

func QuadE(x, y int) {
	// Return if x or y is not positive
	if x <= 0 || y <= 0 {
		return
	}

	// For each row
	for i := 0; i < y; i++ {
		// First row
		if i == 0 {
			fmt.Print("A")
			if x > 1 {
				for j := 0; j < x-2; j++ {
					fmt.Print("B")
				}
				fmt.Print("C")
			}
		} else if i == y-1 { // Last row
			fmt.Print("C")
			if x > 1 {
				for j := 0; j < x-2; j++ {
					fmt.Print("B")
				}
				fmt.Print("A")
			}
		} else { // Middle rows
			fmt.Print("B")
			if x > 1 {
				for j := 0; j < x-2; j++ {
					fmt.Print(" ")
				}
				fmt.Print("B")
			}
		}
		fmt.Println() // New line after each row
	}
}