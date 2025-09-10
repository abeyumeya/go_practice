package main

import (
	"fmt"
	"math/rand/v2"
)

func main() {
	switch rand.N(10) {
	case 9:
		fmt.Println("大吉")
	case 8, 7, 6:
		fmt.Println("吉")
	case 5, 4, 3:
		fmt.Println("中吉")
	case 2, 1:
		fmt.Println("凶")
	case 0:
		fmt.Println("大凶")
	}
}
