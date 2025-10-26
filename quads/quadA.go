package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 3 {
		return
	}

	width := atoi(os.Args[1])
	height := atoi(os.Args[2])

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			if (x == 0 && y == 0) || (x == width-1 && y == 0) {
				fmt.Print("o")
			} else if (x == 0 && y == height-1) || (x == width-1 && y == height-1) {
				fmt.Print("o")
			} else if y == 0 || y == height-1 {
				fmt.Print("-")
			} else if x == 0 || x == width-1 {
				fmt.Print("|")
			} else {
				fmt.Print(" ")
			}
		}
		fmt.Println()
	}
}

func atoi(s string) int {
	n := 0
	for _, c := range s {
		n = n*10 + int(c-'0')
	}
	return n
}
