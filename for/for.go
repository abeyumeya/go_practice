package main

import (
	"fmt"
	"math/rand/v2"
)

func main() {
loop:
	for {
		switch rand.N(2) {
		case 0:
			fmt.Println("表")
		case 1:
			fmt.Println("裏")
			break loop
		}
	}
}
