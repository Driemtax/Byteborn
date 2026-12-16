package tile

import (
	"fmt"
)

type Tile uint8

const (
	NONE Tile = iota
	GRASS
	PATH
	WALL
	Test
	Test2
	Test3
	MAX_TILE_AMOUNT // Has always to be the last enum
)

var TILE_DETAILS = [MAX_TILE_AMOUNT]TileDetail{
	{name: "None", tileName: "tile_000"},
	{name: "Grass", tileName: "tile_020"},
	{name: "Path", tileName: "tile_026"},
	{name: "Wall", tileName: "tile_027"},
	{name: "Test", tileName: "tile_038"},
	{name: "Test2", tileName: "tile_040"},
	{name: "Test3", tileName: "tile_106"},
}

func NewTile(noiseValue float32) Tile {
	if noiseValue < -0.5 {
		return GRASS
	} else if noiseValue < 0 {
		return PATH
	} else if noiseValue < 0.45 {
		return Test2
	} else if noiseValue < 0.8 {
		return Test3
	}
	return WALL
}

func (t Tile) GetDetails() *TileDetail {
	if t > MAX_TILE_AMOUNT {
		return &TILE_DETAILS[0]
	}
	return &TILE_DETAILS[t]
}

func (t Tile) String() string {
	return fmt.Sprintf("Tile%+v", TILE_DETAILS[t])
}

func (t Tile) Display() string {
	return TILE_DETAILS[t].Abbreviation()
}
