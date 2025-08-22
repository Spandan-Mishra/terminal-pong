package main

import (
	"fmt"
	"image/color"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/font/basicfont"
)

const (
	screenWidth  = 640
	screenHeight = 480
	ballSpeed    = 3
	paddleSpeed  = 6
)

type Object struct {
	X, Y, W, H int
}

type Paddle struct {
	Object
}

type Ball struct {
	Object
	dxdt int
	dydt int
}

type Game struct {
	paddle1 Paddle
	paddle2 Paddle
	ball    Ball
	score1  int
	score2  int
}

func main() {
	ebiten.SetWindowTitle("Welcome to Pong!")
	ebiten.SetWindowSize(screenWidth, screenHeight)

	paddle1 := Paddle{
		Object: Object{
			X: 0,
			Y: 200,
			W: 15,
			H: 100,
		},
	}
	paddle2 := Paddle{
		Object: Object{
			X: 625,
			Y: 200,
			W: 15,
			H: 100,
		},
	}
	ball := Ball{
		Object: Object{
			X: 320,
			Y: 240,
			W: 15,
			H: 15,
		},
		dxdt: ballSpeed,
		dydt: ballSpeed,
	}

	g := &Game{
		paddle1: paddle1,
		paddle2: paddle2,
		ball:    ball,
	}

	err := ebiten.RunGame(g)
	if err != nil {
		log.Fatal(err)
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func (g *Game) Draw(screen *ebiten.Image) {
	vector.DrawFilledRect(screen,
		float32(g.paddle1.X), float32(g.paddle1.Y),
		float32(g.paddle1.W), float32(g.paddle1.H),
		color.White, false,
	)

	vector.DrawFilledRect(screen,
		float32(g.paddle2.X), float32(g.paddle2.Y),
		float32(g.paddle2.W), float32(g.paddle2.H),
		color.White, false,
	)

	vector.DrawFilledRect(screen,
		float32(g.ball.X), float32(g.ball.Y),
		float32(g.ball.W), float32(g.ball.H),
		color.White, false,
	)

	score1Str := "Player1 Score: " + fmt.Sprint(g.score1)
	text.Draw(screen, score1Str, basicfont.Face7x13, 10, 10, color.White)

	score2Str := "Player2 Score: " + fmt.Sprint(g.score2)
	text.Draw(screen, score2Str, basicfont.Face7x13, 500, 10, color.White)
}

func (g *Game) Update() error {
	g.paddle1.MoveOnKeyPress()
	g.paddle2.MoveOnKeyPress()
	g.ball.Move()
	g.CollideWithWall()
	g.CollideWithPaddle()
	return nil
}

func (p *Paddle) MoveOnKeyPress() {
	if p.X == 0 {
		if ebiten.IsKeyPressed(ebiten.KeyW) && p.Y > 0 {
			p.Y -= paddleSpeed
		} else if ebiten.IsKeyPressed(ebiten.KeyS) && p.Y+p.H < screenHeight {
			p.Y += paddleSpeed
		}
	} else {
		if ebiten.IsKeyPressed(ebiten.KeyArrowUp) && p.Y > 0 {
			p.Y -= paddleSpeed
		} else if ebiten.IsKeyPressed(ebiten.KeyArrowDown) && p.Y+p.H < screenHeight {
			p.Y += paddleSpeed
		}
	}
}

func (b *Ball) Move() {
	b.X += b.dxdt
	b.Y += b.dydt
}

func (g *Game) Reset() {
	g.ball.X = 320
	g.ball.Y = 240
	g.ball.dxdt = ballSpeed
}

func (g *Game) CollideWithWall() {
	if g.ball.X <= 0 {
		g.score2++
		g.Reset()
	} else if g.ball.X >= screenWidth {
		g.score1++
		g.Reset()
	} else if g.ball.Y <= 0 {
		g.ball.dydt = ballSpeed
	} else if g.ball.Y >= screenHeight {
		g.ball.dydt = -ballSpeed
	}
}

func (g *Game) CollideWithPaddle() {
	if (g.ball.X <= g.paddle1.X+g.paddle1.W && g.ball.Y >= g.paddle1.Y && g.ball.Y <= g.paddle1.Y+g.paddle1.H) || (g.ball.X >= g.paddle2.X-g.paddle2.W && g.ball.Y >= g.paddle2.Y && g.ball.Y <= g.paddle2.Y+g.paddle2.H) {
		g.ball.dxdt = -g.ball.dxdt
		if g.ball.dxdt < 0 {
			g.ball.dxdt -= ballSpeed
		} else {
			g.ball.dxdt += ballSpeed
		}
	}
}
