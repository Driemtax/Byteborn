package world

import (
	"fmt"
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
func (this *World) UpdateCamera(camTarget types.Vec2, dt float64) error {
	centerOffset := isoUnproject(
		float64(config.WINDOW_WIDTH)/2,
		float64(config.WINDOW_HEIGHT)/2,
	)
	this.cameraTarget = this.clampCamera(camTarget.Sub(centerOffset))

	diff := this.cameraTarget.Sub(this.cameraPos)
	moveStep := diff.Mul(this.cameraSpeed * dt)
	moveStepLength := moveStep.Len()
	if moveStepLength > diff.Len() || moveStepLength < 0.5 {
		this.cameraPos = this.cameraTarget
	} else {
		this.cameraPos = this.cameraPos.Add(moveStep)
	}

	this.cameraPos = this.clampCamera(this.cameraPos)

	if ebiten.Tick()%200 == 0 {
		fmt.Println("Pruning")
		this.tree.Prune()
	}

	return nil
}

func (this *World) Draw(screen *ebiten.Image) {
	screenWidth, screenHeight := screen.Bounds().Dx(), screen.Bounds().Dy()
	tl, br := visibleWorldBounds(
		this.cameraPos,
		float64(screenWidth),
		float64(screenHeight),
	)
	chunkNodes := this.tree.GetChunkNodesTouchingSquare(
		tl,
		br,
	)
	for _, node := range chunkNodes {
		node.Draw(screen, this.cameraPos)
	}
}

func (this *World) GetCameraPos() types.Vec2 {
	return this.cameraPos
}
