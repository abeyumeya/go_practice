package main

import (
	"github.com/eihigh/miniten"
)

type player struct {
	x     float64
	y     float64
	vy    float64
	inAir bool
}

var (
	ground = 300.0
	p      player
)

func main() {
	p.y = ground - 38
	miniten.Run(draw)
}

func draw() {
	miniten.DrawRect(0, int(ground)-10, 640, 360)

	// 左右移動
	if miniten.IsLeft() {
		p.x -= 3
	}
	if miniten.IsRight() {
		p.x += 3
	}
	// 空中モードどうかで挙動を変える
	if p.inAir {
		// 落下
		p.vy += 0.4
		p.y += p.vy
		// 着地判定
		if ground-38 < p.y {
			p.y = ground - 38
			// 着地したら地上モードへ
			p.inAir = false
		}
	} else {
		// ジャンプ
		if miniten.IsUp() {
			p.vy = -10
			// ジャンプしたら空中モードへ
			p.inAir = true
		}
	}

	miniten.DrawImage("chikabu.png", int(p.x), int(p.y))
}
