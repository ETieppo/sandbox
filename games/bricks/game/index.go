package game

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/mlange-42/ark/ecs"
	"log"
)

const (
	SCREEN_WIDTH  = 800.
	SCREEN_HEIGHT = 800.
	DEFAULT_VEL   = 10.
)

var (
	world = ecs.NewWorld()
	game  = &GameProps{
		world,
		false,
		[]UpdateHandlerType{},
		[]DrawHandlerType{},
		[]InitHandlerType{},
	}
)

type GameProps struct {
	world           *ecs.World
	game_over       bool
	update_handlers []UpdateHandlerType
	draw_handlers   []DrawHandlerType
	init_handlers   []InitHandlerType
}

func (g *GameProps) Update() error {
	if !g.game_over {
		for _, handler := range g.update_handlers {
			handler(g)
		}
	} else {
		RecordDrawHandler(DrawGameOver)
	}
	return nil
}

func (g *GameProps) Draw(screen *ebiten.Image) {
	for _, handler := range g.draw_handlers {
		handler(g, screen)
	}
	screen.DrawImage(ball_image, &ebiten.DrawImageOptions{})
}

func (g *GameProps) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return SCREEN_WIDTH, SCREEN_HEIGHT
}

func RecordUpdateHandler(handler UpdateHandlerType) {
	game.update_handlers = append(game.update_handlers, handler)
}

func RecordDrawHandler(handler DrawHandlerType) {
	game.draw_handlers = append(game.draw_handlers, handler)
}

func RecordInitHandler(handler InitHandlerType) {
	game.init_handlers = append(game.init_handlers, handler)
}

func Run() {
	ebiten.SetWindowSize(SCREEN_WIDTH, SCREEN_HEIGHT)
	ebiten.SetWindowTitle("Bricks")

	for _, handler := range game.init_handlers {
		handler(game)
	}

	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
