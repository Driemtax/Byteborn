package chunk

import (
	"fmt"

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

	chunk *Chunk
	depth int // The depth of the chunknode inside the quadtree

	topLeftNode  *Node
	topRightNode *Node
	botLeftNode  *Node
	botRightNode *Node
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
	var tl string = ""
	if this.topLeftNode != nil {
		tl += this.topLeftNode.stringR(depth + 1)
	}
	var tr string = ""
	if this.topRightNode != nil {
		tr += this.topRightNode.stringR(depth + 1)
	}
	var bl string = ""
	if this.botLeftNode != nil {
		bl += this.botLeftNode.stringR(depth + 1)
	}
	var br string = ""
	if this.botRightNode != nil {
		br += this.botRightNode.stringR(depth + 1)
	}
	return fmt.Sprintf("ChunkNode{\n%s topLeft:%+v,\n%s topRight:%+v,\n%s hasChunk:%s,\n%s tl: %s,\n%s tr: %s,\n%s bl: %s,\n%s br: %s\n%s}", indentation, this.topLeft, indentation, this.botRight, indentation, hasChunk, indentation, tl, indentation, tr, indentation, bl, indentation, br, indentation)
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
	if this.depth == config.CHUNK_TREE_MAX_DEPTH {
		if this.chunk == nil {
			// Create the chunk if it has not been created yet
			this.chunk = newChunk(this, genCtx)
		}
		return []*Node{this}
	}

	if this.topLeftNode == nil {
		this.createChildren()
	}

	chunkNodes := []*Node{}
	chunkNodes = append(chunkNodes, this.topLeftNode.getChunkNodesTouchingSquare(tl, br, genCtx)...)
	chunkNodes = append(chunkNodes, this.topRightNode.getChunkNodesTouchingSquare(tl, br, genCtx)...)
	chunkNodes = append(chunkNodes, this.botLeftNode.getChunkNodesTouchingSquare(tl, br, genCtx)...)
	chunkNodes = append(chunkNodes, this.botRightNode.getChunkNodesTouchingSquare(tl, br, genCtx)...)

	return chunkNodes
}

func (this *Node) createChildren() {
	if this.depth == config.CHUNK_TREE_MAX_DEPTH {
		return
	}

	parentWidth := this.botRight.X - this.topLeft.X
	parentHeight := this.botRight.Y - this.topLeft.Y
	centerDisplacementWidth := parentWidth / 2
	centerDisplacementHeight := parentHeight / 2
	nextDepth := this.depth + 1

	// Top Left
	this.topLeftNode = NewNode(
		this.topLeft,
		types.Vec2{X: this.topLeft.X + centerDisplacementWidth, Y: this.topLeft.Y + centerDisplacementHeight},
		nextDepth,
	)
	// Top Right
	this.topRightNode = NewNode(
		types.Vec2{X: this.topLeft.X + centerDisplacementWidth, Y: this.topLeft.Y},
		types.Vec2{X: this.botRight.X, Y: this.topLeft.Y + centerDisplacementHeight},
		nextDepth,
	)
	// Bottom Left
	this.botLeftNode = NewNode(
		types.Vec2{X: this.topLeft.X, Y: this.topLeft.Y + centerDisplacementHeight},
		types.Vec2{X: this.topLeft.X + centerDisplacementWidth, Y: this.botRight.Y},
		nextDepth,
	)
	// Bottom Right
	this.botRightNode = NewNode(
		types.Vec2{X: this.topLeft.X + centerDisplacementWidth, Y: this.topLeft.Y + centerDisplacementHeight},
		this.botRight,
		nextDepth,
	)
}

// Checks if the current chunk touches the given square defined by two points
func (this *Node) touchesSq(tl, br types.Vec2) bool {
	return util.SquareCollides(tl, br, this.topLeft, this.botRight)
}
