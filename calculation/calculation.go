package main

import (
	"fmt"
	"math/rand/v2"
)

func main() {
	fmt.Println("ダイス1:", rand.N(6)+1, "ダイス2:", rand.N(6)+1)
}
