package jump_pyonchi

import (
	"embed"
	"math/rand/v2"

	"github.com/eihigh/miniten"
)

var (
	y  = 0.0
	vy = 0.0

	frames = 0
	wallXs = []int{}
	wallYs = []int{}

	scene         = "title"
	isPrevClicked = false
	isJustClicked = false

	hiScore = 0
)

//go:embed *.png
var fsys embed.FS

func Main() {
	miniten.Run(draw)
}

func draw() {
	miniten.DrawImageFS(fsys, "sky.png", 0, 0)

	isJustClicked = !isPrevClicked && miniten.IsClicked()
	// 次のフレームに備えて、クリックされたかを保存しておく
	isPrevClicked = miniten.IsClicked()

	switch scene {
	case "title":
		drawTitle()

	case "game":
		drawGame()

	case "gameover":
		drawGameover()

	}
}

func drawTitle() {
	miniten.DrawImageFS(fsys, "pyonti-.png", 100, int(y))
	miniten.Println("ぴょんちーゲーム！！！！！！！！")
	miniten.Println("クリックしてスタート")
	if isJustClicked {
		scene = "game"
	}
}

func drawGame() {
	if miniten.IsClicked() {
		vy = -6
	}
	vy += 0.5
	y += vy

	if 315 < y {
		y = 315
	}
	if y < 0 {
		y = 0
	}

	miniten.DrawImageFS(fsys, "pyonti-.png", 100, int(y))

	//壁の追加から
	frames += 1
	if frames%100 == 0 {
		holeY := rand.N(200)
		holeHeight := 100

		// wallXs = append(wallXs, 450)
		wallXs = append(wallXs, 640)
		wallYs = append(wallYs, holeY-360)

		wallXs = append(wallXs, 640)
		wallYs = append(wallYs, holeY+holeHeight)

	}

	for i := range wallXs {
		wallXs[i] -= 3
	}

	for i := range wallXs {
		miniten.DrawImageFS(fsys, "sirokuma.png", wallXs[i], wallYs[i])
	}

	cx := 100 + 60/2
	cy := int(y) + 46/2

	for i := range wallXs {
		left := wallXs[i]
		right := left + 100

		top := wallYs[i]
		bottom := top + 360
		if left < cx && cx < right && top < cy && cy < bottom {
			scene = "gameover"
			if hiScore < frames {
				hiScore = frames
			}
		}

	}

	miniten.Println("Score:", frames)
	miniten.Println("HiScore:", hiScore)
}

func drawGameover() {
	miniten.DrawImageFS(fsys, "pyonti-.png", 100, int(y))

	// すべての壁を描画（drawGameからコピペ）
	for i := range wallXs {
		miniten.DrawImageFS(fsys, "sirokuma.png", wallXs[i], wallYs[i])
	}

	miniten.Println("Game Over")
	miniten.Println("Score:", frames)
	miniten.Println("HiScore:", hiScore)

	if isJustClicked {
		scene = "title"

		y = 0.0
		vy = 0.0
		frames = 0
		wallXs = []int{}
		wallYs = []int{}
	}
}
