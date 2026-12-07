package game

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/mlange-42/ark/ecs"
)

const (
	BALL_SIZE      = 10
	SURFACE_GRIP   = 0.5
	MAX_BALL_VEL_X = DEFAULT_VEL * 1.5
)

var (
	ball_start_pos = &Position{
		x: paddle_start_pos.x + 170,
		y: paddle_start_pos.y + (2 * BALL_SIZE) + TOUCH_THRESHOLD,
	}
	ball_size  = SizeProps{BALL_SIZE, BALL_SIZE}
	ball_image = ebiten.NewImage(BALL_SIZE, BALL_SIZE)
	ball_tint  = color.NRGBA{0xa3, 0xa9, 0xa4, 0xa2}
)

type Balls struct {
	DefaultMod[Balls]
}

func bounce_ball(pos *Position, vel *Velocity, target_pos *Position, target_size SizeProps, target_vel Velocity) bool {
	if !is_overlapping(pos, ball_size, target_pos, target_size) {
		return false
	}

	relative_x, relative_y := vel.x-target_vel.x, vel.y-target_vel.y
	depth_x, elapsed_x := axis_penetration(pos.x, ball_size.width, target_pos.x, target_size.width, relative_x)
	depth_y, elapsed_y := axis_penetration(pos.y, ball_size.height, target_pos.y, target_size.height, relative_y)

	if elapsed_x < elapsed_y {
		pos.x -= depth_x
		vel.x = target_vel.x - relative_x
	} else if relative_y != 0 {
		pos.y -= depth_y
		vel.y = target_vel.y - relative_y
		vel.x += target_vel.x * SURFACE_GRIP
	}

	vel.x = max(-MAX_BALL_VEL_X, min(MAX_BALL_VEL_X, vel.x))
	return true
}

func bounce_balls(g *GameProps, target_pos *Position, target_size SizeProps, target_vel Velocity) bool {
	filter := ecs.NewFilter3[Position, Velocity, Balls](g.world)
	query := filter.Query()
	has_bounced := false

	for query.Next() {
		pos, vel, _ := query.Get()

		if bounce_ball(pos, vel, target_pos, target_size, target_vel) {
			has_bounced = true
		}
	}
	return has_bounced
}

func (b *Balls) update(g *GameProps) {
	filter := ecs.NewFilter3[Position, Velocity, Balls](g.world)
	query := filter.Query()
	despawn_entities := []ecs.Entity{}

	for query.Next() {
		pos, vel, _ := query.Get()

		if pos.x <= 0 && vel.x < 0 {
			vel.x = -vel.x
		}

		if pos.x >= SCREEN_WIDTH && vel.x > 0 {
			vel.x = -vel.x
		}

		if pos.y <= 0 && vel.y < 0 {
			vel.y = -vel.y
		}

		if pos.y >= SCREEN_HEIGHT && vel.y > 0 {
			despawn_entities = append(despawn_entities, query.Entity())
		}

		pos.x += vel.x
		pos.y += vel.y
	}

	if query.Count() <= 0 {
		g.game_over = true
	}

	for _, e := range despawn_entities {
		g.world.RemoveEntity(e)
	}
}

func (*Balls) init(g *GameProps) {
	balls := ecs.NewMap4[Position, Velocity, Balls, SpriteProps](g.world)

	for range 1 {
		_ = balls.NewEntity(
			ball_start_pos,
			&Velocity{x: 10, y: -10},
			&Balls{},
			&SpriteProps{
				ball_image,
				ball_tint,
			},
		)
	}
}

func init() {
	balls := &Balls{}
	ball_image.Fill(ball_tint)
	RecordInitHandler(balls.init)
	RecordDrawHandler(balls.Draw)
	RecordUpdateHandler(balls.update)
}
