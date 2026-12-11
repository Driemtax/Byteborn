package chunk

import (
	"github.com/Driemtax/Byteborn/internal/world/generation"
	"github.com/Driemtax/Byteborn/pkg/types"
	"github.com/hajimehoshi/ebiten/v2"
)

type Tree struct {
	root   *Node
	genCtx *generation.Ctx
}

func NewTree(worldSize float64, generationCtx *generation.Ctx) *Tree {
	depth := 0
	return &Tree{
		root: NewNode(
			types.Vec2{X: 0, Y: 0}, types.Vec2{X: worldSize, Y: worldSize},
			depth,
		),
		genCtx: generationCtx,
	}
}

func (this *Tree) GetChunkNodesTouchingSquare(tl, br types.Vec2) []*Node {
	return this.root.getChunkNodesTouchingSquare(tl, br, this.genCtx)
}

func (this *Tree) Prune() {
	// TPS * 60 = 1MinuteOfTicks
	// 1MinuteOfTicks * 5 = 5MinutesOfTicks
	preserve := int64(ebiten.TPS() * 60 * 5)
	cutOff := ebiten.Tick() - preserve
	pruneChunkNode(this.root, cutOff)
}

func (this *Tree) NodeAmount() int {
	return countNodes(this.root)
}

func countNodes(node *Node) int {
	result := 1
	for i := range node.nodes {
		if node.nodes[i] != nil {
			result += countNodes(node.nodes[i])
		}
	}

	return result
}

func pruneChunkNode(node *Node, cutOff int64) bool {
	if node.lastSeen < cutOff {
		return true
	}

	for i := range node.nodes {
		if node.nodes[i] != nil {
			remove := pruneChunkNode(node.nodes[i], cutOff)
			if remove {
				node.nodes[i] = nil
			}
		}
	}

	return false
}
