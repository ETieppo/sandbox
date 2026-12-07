package game

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/mlange-42/ark/ecs"
)

const (
	TOUCH_THRESHOLD = 2.
)

type Position struct{ x, y float64 }
type Velocity struct{ x, y float64 }
type DrawHandlerType = func(*GameProps, *ebiten.Image)
type UpdateHandlerType = func(*GameProps)
type InitHandlerType = func(*GameProps)

type SpriteProps struct {
	img  *ebiten.Image
	tint color.NRGBA
}

type DefaultMod[T any] struct {
	DrawHandlerType
	UpdateHandlerType
}

func (m *DefaultMod[T]) Draw(g *GameProps, screen *ebiten.Image) {
	filter := ecs.NewFilter2[Position, SpriteProps](g.world)
	query := filter.Query()

	for query.Next() {
		pos, sprite := query.Get()
		opts := &ebiten.DrawImageOptions{}
		opts.GeoM.Translate(float64(pos.x), float64(pos.y))
		opts.ColorScale.ScaleWithColor(sprite.tint)
		screen.DrawImage(sprite.img, opts)
	}
}
