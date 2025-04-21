package piscine

import "fmt"

func QuadC(x, y int) {
    // If x or y is less than or equal to zero, we do nothing
    if x <= 0 || y <= 0 {
        return
    }

    // Top row
    for i := 0; i < x; i++ {
        if i == 0 {
            fmt.Print("A")
        } else if i == x-1 {
            fmt.Print("A")
        } else {
            fmt.Print("B")
        }
    }
    fmt.Println()

    // Middle rows (if height > 2)
    for j := 0; j < y-2; j++ {
        for i := 0; i < x; i++ {
            if i == 0 || i == x-1 {
                fmt.Print("B")
            } else {
                fmt.Print(" ")
            }
        }
        fmt.Println()
    }

    // Bottom row (if height > 1)
    if y > 1 {
        for i := 0; i < x; i++ {
            if i == 0 {
                fmt.Print("C")
            } else if i == x-1 {
                fmt.Print("C")
            } else {
                fmt.Print("B")
            }
        }
        fmt.Println()
    }
}
