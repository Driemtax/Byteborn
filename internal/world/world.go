package world

import (
	"math"
	"math/rand/v2"

	"github.com/Driemtax/Byteborn/internal/config"
	"github.com/Driemtax/Byteborn/internal/world/chunk"
	"github.com/Driemtax/Byteborn/internal/world/generation"
	"github.com/Driemtax/Byteborn/pkg/types"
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

// Moves the camera towards the given camTarget
// The cam target position has to be passed in grid coordinates
func (w *World) UpdateCamera(camTarget types.Vec2, dt float64) error {
	centerOffset := isoUnproject(
		float64(config.WINDOW_WIDTH)/2,
		float64(config.WINDOW_HEIGHT)/2,
	)
	w.cameraTarget = w.clampCamera(camTarget.Sub(centerOffset))

	diff := w.cameraTarget.Sub(w.cameraPos)
	moveStep := diff.Mul(w.cameraSpeed * dt)
	moveStepLength := moveStep.Len()
	if moveStepLength > diff.Len() || moveStepLength < 0.5 {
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

func (w *World) GetCameraPos() types.Vec2 {
	return w.cameraPos
}
