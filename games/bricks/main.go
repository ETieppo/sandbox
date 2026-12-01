package main

import (
	"log"
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/mlange-42/ark/ecs"
)

// var img ebiten.Image = ebiten.NewImage(2, 2, ebiten.FilterDefault)

type Position struct {
	X, Y float64
}

type Velocity struct {
	DX, DY float64
}

type GameProps struct {
	world *ecs.World
}

func (g *GameProps) Update() error {
	filter := ecs.NewFilter2[Position, Velocity](g.world)
	query := filter.Query()

	for query.Next() {
		pos, vel := query.Get()
		pos.X += vel.DX
		pos.Y += vel.DY
	}

	ebiten.NewImage(10, 10)

	return nil
}

func (g *GameProps) Draw(screen *ebiten.Image) {

}

func (g *GameProps) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return 320, 240
}

func main() {
	world := ecs.NewWorld()
	mapper := ecs.NewMap2[Position, Velocity](world)
	game := &GameProps{world}

	for range 1000 {
		_ = mapper.NewEntity(
			&Position{X: rand.Float64() * 100, Y: rand.Float64() * 100},
			&Velocity{DX: rand.NormFloat64(), DY: rand.NormFloat64()},
		)
	}

	ebiten.SetWindowSize(640, 480)
	ebiten.SetWindowTitle("Your game's title")

	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
