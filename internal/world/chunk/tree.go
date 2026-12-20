package chunk

import (
	"sync"
	"time"

	"github.com/Driemtax/Byteborn/internal/world/generation"
	"github.com/Driemtax/Byteborn/pkg/types"
)

// I just guessed some values idk
// if they are good or not...
const (
	pruneInterval = 15 * time.Second
	staleAfter    = 30 * time.Second
)

type Tree struct {
	root          *Node
	genCtx        *generation.Ctx
	mu            sync.Mutex
	stopPruning   chan struct{}
	pruningDone   chan struct{}
	stopPruningMu sync.Once
}

func NewTree(worldSize float64, generationCtx *generation.Ctx) *Tree {
	depth := 0
	tree := &Tree{
		root: NewNode(
			types.Vec2{X: 0, Y: 0}, types.Vec2{X: worldSize, Y: worldSize},
			depth,
		),
		genCtx:      generationCtx,
		stopPruning: make(chan struct{}),
		pruningDone: make(chan struct{}),
	}
	go tree.pruneLoop()
	return tree
}

func (this *Tree) GetChunkNodesTouchingSquare(tl, br types.Vec2) []*Node {
	this.mu.Lock()
	defer this.mu.Unlock()
	return this.root.getChunkNodesTouchingSquare(tl, br, this.genCtx)
}

func (this *Tree) Prune() {
	this.mu.Lock()
	defer this.mu.Unlock()

	cutOff := time.Now().Add(-staleAfter)
	for i, child := range this.root.nodes {
		if child != nil && pruneChunkNode(child, cutOff) {
			this.root.nodes[i] = nil
		}
	}
}

func (this *Tree) Close() {
	this.stopPruningMu.Do(func() {
		close(this.stopPruning)
		<-this.pruningDone
	})
}

func (this *Tree) pruneLoop() {
	defer close(this.pruningDone)
	ticker := time.NewTicker(pruneInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			this.Prune()
		case <-this.stopPruning:
			return
		}
	}
}

func (this *Tree) NodeAmount() int {
	this.mu.Lock()
	defer this.mu.Unlock()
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

func pruneChunkNode(node *Node, cutOff time.Time) bool {
	if node.lastSeen.Before(cutOff) {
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
