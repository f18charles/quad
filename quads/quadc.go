package piscine

import "fmt"

func QuadC(x, y int) {
	// checking the constraints for the dimensions
	if x < 0 || y < 0 {
		// if negative not print anything
		return
	} else {
		// loop for the height
		for i := 0; i < y; i++ {
			// logic for the width
			if i == 0 || i == y-1 {
				// loop for the top and bottom
				for j := 0; j < x; j++ {
					if j == 0 || j == x-1 {
						// vertices
						fmt.Print("A")
					} else {
						// edges
						fmt.Print("B")
					}
				}
			} else {
				// loop for the edges and centre space
				for j := 0; j < x; j++ {
					if j == 0 || j == x-1 {
						// edges
						fmt.Print("B")
					} else {
						// centre space
						fmt.Print(" ")
					}
				}
			}
			// moving to the next line after each line is printed
			fmt.Println()
		}
	}
}
