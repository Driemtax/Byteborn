package player

import (
	"image"

	"github.com/Driemtax/Byteborn/internal/config"
	iso "github.com/Driemtax/Byteborn/pkg/isometric"
	"github.com/Driemtax/Byteborn/pkg/types"
	"github.com/Driemtax/Byteborn/pkg/util"
	"github.com/hajimehoshi/ebiten/v2"
)

type Player struct {
	Size      types.Vector2D
	Pos       types.Vector2D
	Speed     float64
	IsRunning bool

	// asset management
	spriteSheet    *ebiten.Image
	lookDirection  int
	animationCount int
	IsMoving       bool
	LastDirection  types.Vector2D
}

type LookDirection int

const (
	LEFT LookDirection = iota
	DOWN
	RIGHT
	UP
)

func (d LookDirection) String() string {
	switch d {
	case LEFT:
		return "LEFT"
	case DOWN:
		return "DOWN"
	case RIGHT:
		return "RIGHT"
	case UP:
		return "UP"
	}
	return "UNKNOWN"
}

// LookDir returns the direction the player is currently facing.
// This is the row index into the sprite sheet.
func (p *Player) LookDir() LookDirection {
	return LookDirection(p.lookDirection)
}

// AnimationFrame returns the current column index into the sprite sheet.
// 0 is the standing pose, 1 and 2 are the walking poses.
func (p *Player) AnimationFrame() int {
	return p.animationCount
}

const (
	HEIGHT = config.WINDOW_HEIGHT
	WIDHT  = config.WINDOW_WIDTH
	SPEED  = config.PLAYER_SPEED

	TICK_UPDATE = config.TICK_UPDATE
)

func NewPlayer() *Player {
	return &Player{
		Size:           types.NewVector2D(32, 32),
		Pos:            types.NewVector2D(WIDHT/2, HEIGHT/2),
		Speed:          SPEED,
		IsRunning:      false,
		spriteSheet:    util.LoadAsset("assets/Poke3.png"),
		lookDirection:  int(DOWN),
		animationCount: 0,
		IsMoving:       false,
	}
}

// Updates the animationCount based on the tick count and the config on how fast the animation should be played
func (p *Player) UpdateAC() {
	if p.IsMoving {
		if ebiten.Tick()%int64(TICK_UPDATE) == 0 {
			p.animationCount = 1 + (p.animationCount & 1) // = p.animationCount % 2
		}
	} else {
		p.animationCount = 0 // standing position sprite
	}
}

// Updates the lookDirection of the player based on the last move it made.
// Diagonal movement results in a look direction of left or right
func (p *Player) UpdateLookDirection() {
	switch {
	case p.LastDirection.Eq(iso.LEFT):
		p.lookDirection = int(LEFT)
	case p.LastDirection.Eq(iso.RIGHT):
		p.lookDirection = int(RIGHT)
	case p.LastDirection.Eq(iso.UP):
		p.lookDirection = int(UP)
	case p.LastDirection.Eq(iso.DOWN):
		p.lookDirection = int(DOWN)
	}
}

func (p *Player) Move(dir types.Vector2D) error {
	actualSpeed := p.Speed
	if p.IsRunning {
		actualSpeed *= 1.5
	}

	// Normalize the direction. That garantuees, that diagonal movement is NOT faster as horizontal or vertical movement.
	// See docs for further details.
	dir = dir.Normalize()

	// calculate velocity of movement
	v := dir.Mul(actualSpeed)

	newPos := types.NewVector2D(0, 0)

	// Apply the move. This function holds for all directions. See documentation for further eplanations on this formula
	newPos.X = p.Pos.X + v.X
	newPos.Y = p.Pos.Y + v.Y

	// TODO: Check if newPos is legit with map api (cant walk on water etc.)
	// For now we assume it is.
	p.Pos.X = newPos.X
	p.Pos.Y = newPos.Y

	return nil
}

func (p *Player) Draw(screen *ebiten.Image, cameraPos types.Vec2) {
	// Get the coordinates of the correct sprite from spriteSheet
	xStart := p.animationCount * int(p.Size.X)
	yStart := p.lookDirection * int(p.Size.Y)
	xEnd := xStart + int(p.Size.X)
	yEnd := yStart + int(p.Size.Y)

	// create a Rectangle to cut out the sprite of the spriteSheet
	portion := image.Rect(xStart, yStart, xEnd, yEnd)
	pixels := p.spriteSheet.SubImage(portion).(*ebiten.Image)

	// lastly just draw the image to the screen at the right position
	op := &ebiten.DrawImageOptions{}
	worldX := (p.Pos.X - cameraPos.X) / float64(config.TILE_SIZE)
	worldY := (p.Pos.Y - cameraPos.Y) / float64(config.TILE_SIZE)
	screenX := (worldX - worldY) * float64(config.TILE_WIDTH_HALF)
	screenY := (worldX + worldY) * float64(config.TILE_HEIGHT_HALF)
	op.GeoM.Translate(screenX, screenY)
	screen.DrawImage(pixels, op)
}
