package game

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/mlange-42/ark/ecs"
)

type Tiles struct {
	DefaultMod[Tiles]
}

const (
	TILE_SIZE   = 100
	TILE_MARGIN = 4
	TILE_COLS   = 5
	TILE_ROWS   = 4
	TILES_TOP   = 10.
	TILES_LEFT  = (SCREEN_WIDTH - TILE_COLS*TILE_SIZE - (TILE_COLS-1)*TILE_MARGIN) / 2
)

var (
	tile_size  = SizeProps{TILE_SIZE, TILE_SIZE / 2}
	tile_image = ebiten.NewImage(TILE_SIZE, TILE_SIZE/2)
	tile_tint  = color.NRGBA{0x03, 0x49, 0xa4, 0xb2}
)

func MapTile(g *GameProps, execute func(pos *Position, tile *Tiles)) {
	filter := ecs.NewFilter2[Position, Tiles](g.world)
	query := filter.Query()

	for query.Next() {
		pos, tile := query.Get()
		execute(pos, tile)
	}
}

func (m *Tiles) update(g *GameProps) {
	filter := ecs.NewFilter2[Position, Tiles](g.world)
	query := filter.Query()
	entities := []ecs.Entity{}

	for query.Next() {
		pos, _ := query.Get()
		is_ball_close := bounce_balls(g, pos, tile_size, Velocity{})

		if is_ball_close || g.game_over {
			entities = append(entities, query.Entity())
		}
	}

	for _, e := range entities {
		g.world.RemoveEntity(e)
	}
}

func (Tiles) init(g *GameProps) {
	tiles := ecs.NewMap3[Position, Tiles, SpriteProps](g.world)
	sprite := &SpriteProps{
		tile_image,
		tile_tint,
	}

	for row := range TILE_ROWS {
		for col := range TILE_COLS {
			_ = tiles.NewEntity(
				&Position{
					x: TILES_LEFT + float64(col)*(tile_size.width+TILE_MARGIN),
					y: TILES_TOP + float64(row)*(tile_size.height+TILE_MARGIN),
				},
				&Tiles{},
				sprite,
			)
		}
	}
}

func init() {
	tiles := &Tiles{}
	tile_image.Fill(tile_tint)
	RecordInitHandler(tiles.init)
	RecordDrawHandler(tiles.Draw)
	RecordUpdateHandler(tiles.update)
}
