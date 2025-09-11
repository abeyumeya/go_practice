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

type pyonti struct {
	x float64
	y float64
}

var (
	frames   = 0
	ground   = 300.0
	p        player
	pyonties = []*pyonti{}
)

func newPyonti() *pyonti {
	return &pyonti{x: 640, y: ground - 50}
}

func (py *pyonti) move() {
	py.x -= 2
}

func (py *pyonti) hit() bool {
	cx, cy := p.x+30/2, p.y+38/2
	return py.x < cx && cx < py.x+50 && py.y < cy && cy < py.y+50
}

func (py *pyonti) draw() {
	miniten.DrawImage("pyonti-2.png", int(py.x), int(py.y))
}

func main() {
	p.y = ground - 38
	miniten.Run(draw)
}

func draw() {
	frames++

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

	if frames%60 == 0 {
		pyonties = append(pyonties, newPyonti())
	}

	for _, py := range pyonties {
		py.move()
	}

	for _, py := range pyonties {
		if py.hit() {
			miniten.Println("当たってるよー")
		}
	}

	for _, py := range pyonties {
		py.draw()

	}
}
