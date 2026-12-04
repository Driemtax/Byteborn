package chunk

import (
	"fmt"
	"image/color"

	"github.com/Driemtax/Byteborn/internal/config"
	am "github.com/Driemtax/Byteborn/internal/world/asset_manager"
	"github.com/Driemtax/Byteborn/internal/world/chunk/tile"
	"github.com/Driemtax/Byteborn/internal/world/generation"
	"github.com/Driemtax/Byteborn/pkg/types"
	"github.com/hajimehoshi/ebiten/v2"
)

type Chunk struct {
	// Using a single line with tile = y * w + x (w => width)
	backgroundTiles [config.CHUNK_SIZE * config.CHUNK_SIZE]tile.Tile
	backgroundImage *ebiten.Image // A rendered image of the chunk that can be drawn
}

// Returns a new chunk
// Each tile will reset to the basic tile type which is NONE
func newChunk(pNode *Node, genCtx *generation.Ctx) *Chunk {
	value := Chunk{}
	for y := range config.CHUNK_SIZE {
		for x := range config.CHUNK_SIZE {
			xnoise := float32(float32(pNode.topLeft.X/config.TILE_SIZE)+float32(x)) * config.NOISE_FREQUENCY
			ynoise := float32(float32(pNode.topLeft.Y/config.TILE_SIZE)+float32(y)) * config.NOISE_FREQUENCY
			noiseValue := genCtx.TerrainGenerator.Eval(xnoise, ynoise)
			value.backgroundTiles[x+config.CHUNK_SIZE*y] = tile.NewTile(noiseValue)
		}
	}
	return &value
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
	return c.backgroundTiles[x+config.CHUNK_SIZE*y]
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
		display += "|" + c.backgroundTiles[i].Display()
	}
	display += "|\n"
	for range config.CHUNK_SIZE {
		display += "+--"
	}
	display += "+\n"
	return display
}

func (c *Chunk) Draw(screen *ebiten.Image, tl types.Vec2) {
	if c.backgroundImage == nil {
		c.renderBackground()
	}

	originX := (tl.X - tl.Y) / config.TILE_SIZE * config.TILE_WIDTH_HALF
	originY := (tl.X + tl.Y) / config.TILE_SIZE * config.TILE_HEIGHT_HALF

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(
		originX-float64(config.CHUNK_SIZE-1)*float64(config.TILE_WIDTH_HALF),
		originY,
	)
	screen.DrawImage(c.backgroundImage, op)
}

// The whole background of the chunk will be rendered into a single image and will then be drawn
// as a single image. So the batch calls to the graphics card will be optimized as much
// as possible...
func (c *Chunk) renderBackground() {
	if c.backgroundImage != nil {
		return
	}
	asset := am.NewAssetManager()

	// The distance between the highest and the lowest tile plus the whole graphic
	width := int((2*config.CHUNK_SIZE-2)*config.TILE_WIDTH_HALF + config.TILE_WIDTH)
	height := int((2*config.CHUNK_SIZE-2)*config.TILE_HEIGHT_HALF + config.TILE_SIZE)
	img := ebiten.NewImage(width, height)

	op := &ebiten.DrawImageOptions{}
	for y := range config.CHUNK_SIZE {
		for x := range config.CHUNK_SIZE {
			tileDetails := c.GetTile(x, y).GetDetails()
			tileImage, err := asset.Get(tileDetails.TileName())
			if err != nil {
				fmt.Println(err)
				tileImage = ebiten.NewImage(config.TILE_WIDTH, config.TILE_HEIGHT)
				tileImage.Fill(color.RGBA{255, 0, 255, 255})
			}
			op.GeoM.Reset()
			op.GeoM.Translate(
				float64(x-y+config.CHUNK_SIZE-1)*float64(config.TILE_WIDTH_HALF),
				float64(x+y)*float64(config.TILE_HEIGHT_HALF),
			)
			img.DrawImage(tileImage, op)
		}
	}
	c.backgroundImage = img
}
