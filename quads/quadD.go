 package piscine

 import "fmt"

 func QuadD(x, y int) {
	if x <= 0 || y <= 0 {
		return
	}
	for i := 0; i < y; i++ {
		if i == 0 || i == y-1 {
			if x == 1 {
				fmt.Print("A")
			} else {
				fmt.Print("A")
				for j := 0; j < x-2; j++ {
					fmt.Print("B")
				}
				fmt.Print("C")
			}
		}else if y > 1 {
			fmt.Print("B")
			for j := 0; j < x-2; j++ {
				fmt.Print(" ")
			}
			if x > 1 {
				fmt.Print("B")
			}
		}
		fmt.Println()
	}
 }