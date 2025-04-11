package piscine

import "fmt"

func QuadA(x, y int) {
	// x is width and y is height
	if x < 0 || y < 0 {
		return
	} else {
		// for loop for the height
		for i := 0; i < y; i++ {

			// printing first and last lines
			if i == 0 || i == (y-1) {
				for j := 0; j < x; j++ {

					// vertices and edges
					
					if j == 0 || j == (x-1) {
						// the vertices
						fmt.Print("o")
					} else {
						//top and bottom edges
						fmt.Print("-")
					}
				}
				// printing inner lines
			} else {
				// printing the sides
				for k := 0; k < x; k++ {
					if k == 0 || k == (x-1) {
						// edges
						fmt.Print("|")
					} else {
						// the space inside the rectangle
						fmt.Print(" ")
					}
				}
			}
			// skip line after printing width
			fmt.Println()
		}
	}
}
