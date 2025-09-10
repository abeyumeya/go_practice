package main

import (
	"fmt"
	"math/rand/v2"
)

func main() {
	// if r := rand.N(2); r == 0 {
	// 	fmt.Println("true", r)
	// } else {
	// 	fmt.Println("false", r)
	// }
	// switch { // switch true と同じ
	// case rand.N(2) == 0:
	// 	fmt.Println("ハズレ")
	// case rand.N(2) == 0:
	// 	fmt.Println("３等当たり！")
	// case rand.N(2) == 0:
	// 	fmt.Println("２等当たり！")
	// default:
	// 	fmt.Println("１等当たり！")
	// }

	switch rand.N(3) {
	case 0:
		fmt.Println("0です")
		fallthrough
	case 1:
		fmt.Println("0または1です")
	default:
		fmt.Println("それ以外です")
	}
	fmt.Println("抽選終了")
}
