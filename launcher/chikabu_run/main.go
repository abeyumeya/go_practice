package chikabu_run

import (
	"embed"
	"math/rand/v2"

	"github.com/eihigh/miniten"
)

// 1. 画像ファイルを埋め込むための記述を追加
//
//go:embed *.png
var fsys embed.FS

// --- 型定義 ---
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

type banana struct {
	x float64
	y float64
}

type banana_kawa struct {
	x      float64
	y      float64
	frames int
}

type enemy interface {
	move()
	hit() bool
	draw()
}

// --- グローバル変数 ---
var (
	frames  = 0
	ground  = 300.0
	p       player
	enemies = []enemy{}
)

// --- ランチャーから呼び出されるメイン関数 ---
func Main() {
	p.y = ground - 38
	miniten.Run(draw)
}

// --- 各種関数 ---
func newPyonti() *pyonti {
	return &pyonti{x: 640, y: ground - 50}
}

func newBanana() *banana {
	return &banana{x: 640, y: ground - 50}
}

func newBanana_kawa() *banana_kawa {
	return &banana_kawa{x: 640, y: ground - 150}
}

func (py *pyonti) move() {
	py.x -= 2
}

func (b *banana) move() {
	b.x -= 4
}

func (b *banana_kawa) move() {
	b.x -= 5
	b.frames++
	if b.frames < 60 {
		b.y += 1.5 // 下降
	} else {
		b.y -= 1.5 // 上昇
		if b.frames > 120 {
			b.frames = 0 // 再び下降モードに
		}
	}
}

func (py *pyonti) hit() bool {
	cx, cy := p.x+30/2, p.y+38/2
	return py.x < cx && cx < py.x+50 && py.y < cy && cy < py.y+50
}

func (b *banana) hit() bool {
	cx, cy := p.x+30/2, p.y+38/2
	return b.x < cx && cx < b.x+50 && b.y < cy && cy < b.y+50
}

func (b *banana_kawa) hit() bool {
	cx, cy := p.x+30/2, p.y+38/2
	return b.x < cx && cx < b.x+50 && b.y < cy && cy < b.y+50
}

// --- 描画メソッド (DrawImageFSを使用するように修正) ---
func (py *pyonti) draw() {
	miniten.DrawImageFS(fsys, "pyonti-2.png", int(py.x), int(py.y))
}

func (b *banana) draw() {
	miniten.DrawImageFS(fsys, "banana.png", int(b.x), int(b.y))
}

func (b *banana_kawa) draw() {
	miniten.DrawImageFS(fsys, "banana_kawa.png", int(b.x), int(b.y))
}

// --- メインの描画ループ関数 ---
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

	// プレイヤーの描画 (DrawImageFSを使用するように修正)
	miniten.DrawImageFS(fsys, "chikabu.png", int(p.x), int(p.y))

	// 敵の生成
	if frames%60 == 0 {
		switch rand.N(3) {
		case 0:
			enemies = append(enemies, newPyonti())
		case 1:
			enemies = append(enemies, newBanana())
		case 2:
			enemies = append(enemies, newBanana_kawa())
		}
	}

	// 敵を移動する
	for _, e := range enemies {
		e.move()
	}

	// 敵との当たり判定
	for _, e := range enemies {
		if e.hit() {
			miniten.Println("当たっている")
		}
	}

	// 敵を描画する
	for _, e := range enemies {
		e.draw()
	}
}
