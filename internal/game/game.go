package game

import (
	"os"

	"github.com/Driemtax/Byteborn/internal/config"
	"github.com/Driemtax/Byteborn/internal/debug"
	"github.com/Driemtax/Byteborn/internal/npc"
	"github.com/Driemtax/Byteborn/internal/player"
	"github.com/Driemtax/Byteborn/internal/scene"
	"github.com/Driemtax/Byteborn/internal/views"
	"github.com/Driemtax/Byteborn/internal/world"
	"github.com/Driemtax/Byteborn/pkg/input"
	"github.com/Driemtax/Byteborn/pkg/util"
	"github.com/hajimehoshi/ebiten/v2"
)

const (
	WIDHT         = config.WINDOW_WIDTH
	HEIGHT        = config.WINDOW_HEIGHT
	SCALE         = config.WINDOW_SCALE
	SCALED_WIDTH  = WIDHT * SCALE
	SCALED_HEIGHT = HEIGHT * SCALE

	TPS = config.TPS

	FONT_SIZE = config.PRESS_START_2P_SIZE
	PADDING   = 20
)

type SCENE_STATE int

const (
	MENU SCENE_STATE = iota
	INGAME
)

func init() {
	ebiten.SetWindowSize(SCALED_WIDTH, SCALED_HEIGHT)
	ebiten.SetWindowTitle("Byteborn by Archaide")
	ebiten.SetTPS(TPS)
}

type Game struct {
	player      *player.Player
	testMonster *npc.Penguin
	input       *input.InputState
	world       *world.World
	font        *util.Font
	overlay     *debug.Overlay

	// ui components
	scene_state SCENE_STATE
	menuScreen  *views.MenuScreen
}

func NewGame() *Game {
	g := &Game{
		font:        util.InitFont(),
		player:      player.NewPlayer(),
		testMonster: npc.NewPenguin("Da geht er der Peter"),
		world:       world.NewWorld(),
		overlay:     debug.NewOverlay(),
		scene_state: MENU,
	}

	g.menuScreen = views.NewMenuScreen(views.MenuActions{
		OnStart:    func() { g.scene_state = INGAME },
		OnSettings: func() {},
		OnQuit:     func() { os.Exit(0) },
	})

	return g
}

func (g *Game) Update() error {
	dt := 1.0 / float64(ebiten.TPS())

	g.input = input.GetInputState()

	// Check for debug overlay
	if g.input.TOGGLE_DEBUG {
		g.overlay.Toggle()
	}

	// Handle input accordingly to selected scene
	switch g.scene_state {
	case MENU:
		g.menuScreen.Update(g.input)
	case INGAME:
		g.handleIngameInput(dt)
	}

	return nil
}

func (g *Game) handleIngameInput(dt float64) {
	// Check for ESC
	if g.input.ESC {
		g.scene_state = MENU
	}

	g.player.Update(*g.input)
	g.testMonster.Update(g.player.Pos)

	g.world.UpdateCamera(g.player.Pos, dt)
}

func (g *Game) Draw(screen *ebiten.Image) {
	// Draw components accordingly to the scene state

	switch g.scene_state {
	case MENU:
		g.drawMenu(screen)
	case INGAME:
		g.drawIngame(screen)
	}
}

func (g *Game) drawMenu(screen *ebiten.Image) {
	// draw all divs to the screen
	g.menuScreen.Draw(screen)
}

func (g *Game) drawIngame(screen *ebiten.Image) {
	g.world.Draw(screen)
	g.player.Draw(screen, g.world.GetCameraPos())
	g.testMonster.Draw(screen, g.world.GetCameraPos())
	g.drawDebugOverlay(screen)
}

// drawDebugOverlay feeds the current game state into the overlay and renders it.
// Everything in here is skipped while the overlay is hidden, so it costs nothing
// during normal play.
func (g *Game) drawDebugOverlay(screen *ebiten.Image) {
	if !g.overlay.Visible() {
		return
	}

	o := g.overlay
	o.Reset()

	o.Section("PERFORMANCE")
	o.Float("FPS", ebiten.ActualFPS(), 1)
	o.Float("TPS", ebiten.ActualTPS(), 1)
	o.Int64("Tick", ebiten.Tick())

	o.Section("PLAYER")
	o.Vec2("Pos", g.player.Pos)
	o.Vec2("LastDir", g.player.LastDirection)
	o.Text("Facing", g.player.LookDir().String())
	o.Int("Frame", g.player.AnimationFrame())
	o.Bool("Moving", g.player.IsMoving)
	o.Bool("Running", g.player.IsRunning)

	o.Section("INPUT")
	if g.input != nil {
		o.Text("Keys", g.input.String())
	}

	o.Draw(screen)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return WIDHT, HEIGHT
}

var _ scene.Scene = (*Game)(nil)
