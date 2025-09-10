package main

import (
	"fmt"
	"slices"
)

func main() {
	xs := []int{100, 200, 300}
	xs = append(xs, 400)
	xs = append(xs, 500)

	xs = slices.Delete(xs, 1, 4)
	for i, x := range xs {
		fmt.Println(i, x)
	}

}
