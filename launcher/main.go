package main

import (
	"fmt"
	"launcher/chikabu_run"
	"launcher/jump_pyonchi"
)

func main() {
	fmt.Println("起動したいゲームの数字を入力してね")
	fmt.Println("0) ぴょんちーげーむ！！！！！")
	fmt.Println("1) 地衣株run")
	input := 0
	fmt.Scan(&input)
	switch input {
	case 0:
		jump_pyonchi.Main()
	case 1:
		chikabu_run.Main()
	}
}
