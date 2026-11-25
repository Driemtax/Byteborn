package world

import (
	"math"
	"math/rand/v2"

	"github.com/Driemtax/Byteborn/internal/config"
	"github.com/Driemtax/Byteborn/internal/world/chunk"
	"github.com/Driemtax/Byteborn/internal/world/generation"
	"github.com/Driemtax/Byteborn/pkg/types"
	"github.com/Driemtax/Byteborn/pkg/util"
	"github.com/hajimehoshi/ebiten/v2"
)

type World struct {
	maxWorldSize float64
	// Camera
	cameraPos    types.Vec2
	cameraTarget types.Vec2
	cameraSpeed  float64
	// Noise Generation
	genCtx *generation.Ctx
	// Chunk Tree
	tree *chunk.Tree
}

func NewWorld() *World {
	maxChunkAmount := math.Pow(2, config.CHUNK_TREE_MAX_DEPTH)
	maxWorldSize := maxChunkAmount * float64(config.CHUNK_WIDTH)
	newGenCtx := generation.NewCtx(rand.Uint32())

	return &World{
		maxWorldSize: maxWorldSize,
		cameraSpeed:  config.CAMERA_SPEED,
		genCtx:       newGenCtx,
		tree:         chunk.NewTree(maxWorldSize, newGenCtx),
	}
}

func (w *World) UpdateCamera(camTarget types.Vec2, dt float64) error {
	centerOffset := isoUnproject(
		float64(config.WINDOW_WIDTH)/2,
		float64(config.WINDOW_HEIGHT)/2,
	)
	w.cameraTarget = w.clampCamera(camTarget.Sub(centerOffset))

	// --- Smoothly move the camera towards the target position (Linear Interpolation - Lerp)

	// Calculate the vector from the current camera position to the target camera position
	diff := w.cameraTarget.Sub(w.cameraPos)
	moveStep := diff.Mul(w.cameraSpeed * dt)
	moveStepLength := moveStep.Len()
	if moveStepLength > diff.Len() || moveStepLength < 0.1 {
		w.cameraPos = w.cameraTarget
	} else {
		w.cameraPos = w.cameraPos.Add(moveStep)
	}

	w.cameraPos = w.clampCamera(w.cameraPos)

	return nil
}

func (w *World) Draw(screen *ebiten.Image) {
	screenWidth, screenHeight := screen.Bounds().Dx(), screen.Bounds().Dy()
	tl, br := visibleWorldBounds(
		w.cameraPos,
		float64(screenWidth),
		float64(screenHeight),
	)
	chunkNodes := w.tree.GetChunkNodesTouchingSquare(
		tl,
		br,
	)
	for _, node := range chunkNodes {
		node.Draw(screen, w.cameraPos)
	}
}

func (w *World) clampCamera(cameraPos types.Vec2) types.Vec2 {
	min, max := visibleWorldBounds(
		types.Vec2{},
		float64(config.WINDOW_WIDTH),
		float64(config.WINDOW_HEIGHT),
	)
	return util.Clamp(
		cameraPos,
		-min.X,
		-min.Y,
		w.maxWorldSize-max.X,
		w.maxWorldSize-max.Y,
	)
}

func visibleWorldBounds(cameraPos types.Vec2, screenWidth, screenHeight float64) (types.Vec2, types.Vec2) {
	screenCorners := [...]types.Vec2{
		{},
		{X: screenWidth},
		{Y: screenHeight},
		{X: screenWidth, Y: screenHeight},
	}
	min := types.Vec2{X: math.Inf(1), Y: math.Inf(1)}
	max := types.Vec2{X: math.Inf(-1), Y: math.Inf(-1)}

	for _, corner := range screenCorners {
		worldPos := cameraPos.Add(isoUnproject(corner.X, corner.Y))
		min.X = math.Min(min.X, worldPos.X)
		min.Y = math.Min(min.Y, worldPos.Y)
		max.X = math.Max(max.X, worldPos.X)
		max.Y = math.Max(max.Y, worldPos.Y)
	}
	return min, max
}

func isoUnproject(screenX, screenY float64) types.Vec2 {
	tileX := (screenX/float64(config.TILE_WIDTH_HALF) + screenY/float64(config.TILE_HEIGHT_HALF)) / 2
	tileY := (screenY/float64(config.TILE_HEIGHT_HALF) - screenX/float64(config.TILE_WIDTH_HALF)) / 2
	return types.Vec2{
		X: tileX * float64(config.TILE_SIZE),
		Y: tileY * float64(config.TILE_SIZE),
	}
}

func (w *World) GetCameraPos() types.Vec2 {
	return w.cameraPos
}
