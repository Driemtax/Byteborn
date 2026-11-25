package chunk

import (
	"fmt"

	"github.com/Driemtax/Byteborn/internal/config"
	am "github.com/Driemtax/Byteborn/internal/world/asset_manager"
	"github.com/Driemtax/Byteborn/internal/world/chunk/tile"
	"github.com/Driemtax/Byteborn/internal/world/generation"
	"github.com/Driemtax/Byteborn/pkg/types"
	"github.com/hajimehoshi/ebiten/v2"
)

// Chunk: A chunk is a piece of the world, it later could contain the map, the enemies and npc's
// that are currently inside of this chunk.
// TODO: Currently it is just a tile map but later it will also contain all the other things...

// Using a single line with tile = y * w + x (w => width)
type Chunk [config.CHUNK_SIZE * config.CHUNK_SIZE]tile.Tile

// Returns a new chunk
// Each tile will reset to the basic tile type which is NONE
func newChunk(pNode *Node, genCtx *generation.Ctx) *Chunk {
	newChunk := Chunk{}
	for y := range config.CHUNK_SIZE {
		for x := range config.CHUNK_SIZE {
			xnoise := float32(float32(pNode.topLeft.X/config.TILE_SIZE)+float32(x)) * config.NOISE_FREQUENCY
			ynoise := float32(float32(pNode.topLeft.Y/config.TILE_SIZE)+float32(y)) * config.NOISE_FREQUENCY
			noiseValue := genCtx.TerrainGenerator.Eval(xnoise, ynoise)
			newChunk[x+config.CHUNK_SIZE*y] = tile.NewTile(noiseValue)
		}
	}
	return &newChunk
}

// The string method won't be implemented because the default methods does already everything we need

// A single tile is 8bit
// A chunk consists of 16*16=>256 Tiles => 256 * 8 => 256 byte
// A cache line is normaly 64 bytes long
// So i need 4 cache lines for a whole chunk thats not to bad
func (c *Chunk) GetTile(x, y int) tile.Tile {
	if x < 0 || y < 0 || x >= config.CHUNK_SIZE || y >= config.CHUNK_SIZE {
		return tile.NONE
	}
	return c[x+config.CHUNK_SIZE*y]
}

// Print a 2D matrix representation of the chunk
func (c *Chunk) Display() string {
	display := ""
	for i := range config.CHUNK_SIZE * config.CHUNK_SIZE {
		if i%config.CHUNK_SIZE == 0 {
			if i > 0 {
				display += "|\n"
			}
			for range config.CHUNK_SIZE {
				display += "+--"
			}
			display += "+\n"
		}
		display += "|" + c[i].Display()
	}
	display += "|\n"
	for range config.CHUNK_SIZE {
		display += "+--"
	}
	display += "+\n"
	return display
}

func (c *Chunk) Draw(screen *ebiten.Image, tl types.Vec2) {
	asset := am.NewAssetManager()
	for y := range config.CHUNK_SIZE {
		for x := range config.CHUNK_SIZE {
			tileDetails := c.GetTile(x, y).GetDetails()
			image, err := asset.Get(tileDetails.TileName())
			if err != nil {
				fmt.Println(err) // Let's build some actual error handling
			}
			op := &ebiten.DrawImageOptions{}
			x := tl.X + float64(x*config.TILE_SIZE)
			y := tl.Y + float64(y*config.TILE_SIZE)
			screenX := (x - y) / float64(config.TILE_SIZE) * float64(config.TILE_WIDTH_HALF)
			screenY := (x + y) / float64(config.TILE_SIZE) * float64(config.TILE_HEIGHT_HALF)
			op.GeoM.Translate(screenX, screenY)
			screen.DrawImage(image, op)
		}
	}
}
