package chunk

import (
	"fmt"
	"time"

	"github.com/Driemtax/Byteborn/internal/config"
	"github.com/Driemtax/Byteborn/internal/world/generation"
	"github.com/Driemtax/Byteborn/pkg/types"
	"github.com/Driemtax/Byteborn/pkg/util"
	"github.com/hajimehoshi/ebiten/v2"
)

// Implementation for a Quad-Tree
type Node struct {
	topLeft  types.Vec2 // The top left corner of the ChunkNode
	botRight types.Vec2 // The bottom right corner of the ChunkNode

	chunk    *Chunk
	depth    int       // The depth of the chunknode inside the quadtree
	lastSeen time.Time // The time this node was last visible

	// [topleft, topright, botleft, botright]
	nodes [4]*Node
}

func NewNode(topLeft, botRight types.Vec2, chunkDepth int) *Node {
	return &Node{
		topLeft:  topLeft,
		botRight: botRight,
		depth:    chunkDepth,
	}
}

func (this *Node) Draw(screen *ebiten.Image, camPos types.Vec2) {
	if this.chunk != nil {
		this.chunk.Draw(screen, this.topLeft.Sub(camPos))
	}
}

// A recursive String() function which will
// travel down the whole chunknode tree
func (this *Node) stringR(depth int) string {
	var hasChunk string
	if this.chunk != nil {
		hasChunk += "true"
	} else {
		hasChunk += "false"
	}
	var indentation string = util.Indent(depth)
	infos := [4]string{}
	for i := range this.nodes {
		if this.nodes[i] != nil {
			infos[i] = this.nodes[i].stringR(depth + 1)
		}
	}
	return fmt.Sprintf(
		"ChunkNode{\n%s topLeft:%+v,\n%s topRight:%+v,\n%s hasChunk:%s,\n%s tl: %s,\n%s tr: %s,\n%s bl: %s,\n%s br: %s\n%s}",
		indentation, this.topLeft,
		indentation, this.botRight,
		indentation, hasChunk,
		indentation, infos[0],
		indentation, infos[1],
		indentation, infos[2],
		indentation, infos[3],
		indentation,
	)
}

func (this Node) String() string {
	return this.stringR(0)
}

// Searches for all chunknodes in the given rectangle.
// If the chunktree hasn't been created to this point,
// the function will create the missing chunks and add
// them to the chunktree.
func (this *Node) getChunkNodesTouchingSquare(tl, br types.Vec2, genCtx *generation.Ctx) []*Node {
	if !this.touchesSq(tl, br) {
		return []*Node{}
	}
	this.lastSeen = time.Now()
	if this.depth == config.CHUNK_TREE_MAX_DEPTH {
		if this.chunk == nil {
			// Create the chunk if it has not been created yet
			this.chunk = newChunk(this, genCtx)
		}
		return []*Node{this}
	}

	this.createChildren()

	chunkNodes := []*Node{}
	for i := range this.nodes {
		if this.nodes[i] != nil {
			chunkNodes = append(chunkNodes, this.nodes[i].getChunkNodesTouchingSquare(tl, br, genCtx)...)
		}
	}
	return chunkNodes
}

func (this *Node) createChildren() {
	if this.depth == config.CHUNK_TREE_MAX_DEPTH {
		return
	}

	mid := types.Vec2{
		X: this.topLeft.X + (this.botRight.X-this.topLeft.X)/2,
		Y: this.topLeft.Y + (this.botRight.Y-this.topLeft.Y)/2,
	}
	p := [3]types.Vec2{this.topLeft, mid, this.botRight}

	for i := range this.nodes {
		if this.nodes[i] != nil {
			continue
		}
		col, row := i%2, i/2
		this.nodes[i] = NewNode(
			types.Vec2{X: p[col].X, Y: p[row].Y},
			types.Vec2{X: p[col+1].X, Y: p[row+1].Y},
			this.depth+1,
		)
	}
}

// Checks if the current chunk touches the given square defined by two points
func (this *Node) touchesSq(tl, br types.Vec2) bool {
	return util.SquareCollides(tl, br, this.topLeft, this.botRight)
}
