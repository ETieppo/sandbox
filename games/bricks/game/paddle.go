package game

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/mlange-42/ark/ecs"
)

var (
	paddle_height    = TILE_SIZE / 12
	paddle_width     = TILE_SIZE
	paddle_size      = SizeProps{float64(paddle_width), float64(paddle_height)}
	paddle_image     = ebiten.NewImage(paddle_width, paddle_height)
	paddle_tint      = color.NRGBA{0xa3, 0xa9, 0xa4, 0xa2}
	paddle_start_pos = Position{
		x: float64((SCREEN_WIDTH - paddle_width) / 2),
		y: float64(SCREEN_HEIGHT - paddle_height*2),
	}
)

type Paddle struct {
	DefaultMod[Paddle]
}

func (p *Paddle) update(g *GameProps) {
	filter := ecs.NewFilter2[Position, Paddle](g.world)
	query := filter.Query()
	despawn_paddle := []ecs.Entity{}

	for query.Next() {
		pos, _ := query.Get()
		vel := Velocity{x: 0, y: 0}

		if ebiten.IsKeyPressed(ebiten.KeyH) && (pos.x-10) >= 0 {
			pos.x -= DEFAULT_VEL
			vel.x -= DEFAULT_VEL
		}

		if ebiten.IsKeyPressed(ebiten.KeyL) && (pos.x+10) >= 0 && (pos.x+float64(paddle_width)) <= SCREEN_WIDTH {
			pos.x += DEFAULT_VEL
			vel.x += DEFAULT_VEL
		}

		bounce_balls(g, pos, paddle_size, vel)

		if g.game_over {
			despawn_paddle = append(despawn_paddle, query.Entity())
		}
	}

	for _, p := range despawn_paddle {
		g.world.RemoveEntity(p)
	}
}

func (Paddle) init(g *GameProps) {
	paddle := ecs.NewMap4[Position, Velocity, Paddle, SpriteProps](g.world)
	sprite := &SpriteProps{
		paddle_image,
		paddle_tint,
	}

	for range 1 {
		_ = paddle.NewEntity(
			&paddle_start_pos,
			&Velocity{x: 0, y: 0},
			&Paddle{},
			sprite,
		)
	}
}

func init() {
	paddle := &Paddle{}
	paddle_image.Fill(paddle_tint)
	RecordInitHandler(paddle.init)
	RecordUpdateHandler(paddle.update)
	RecordDrawHandler(paddle.Draw)
}
