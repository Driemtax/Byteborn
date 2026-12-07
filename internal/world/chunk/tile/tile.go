package tile

import (
	"fmt"
	"math"

	"github.com/Driemtax/Byteborn/internal/config"
	"github.com/Driemtax/Byteborn/internal/world/generation"
)

type Tile uint8

const (
	NONE Tile = iota
	PATH0
	PATH1
	PATH2
	PATH3
	PATH4
	PATH5
	PATH6
	PATH7
	PATH8
	PATH9
	DRYLAND10
	DRYLAND11
	DRYLAND12
	DRYLAND13
	DRYLAND14
	DRYLAND15
	DRYLAND16
	WETLAND17
	WETLAND18
	WETLAND19
	WETLAND20
	WETLAND21
	MEADOW22
	MEADOW23
	MEADOW24
	FOREST25
	FOREST26
	FOREST27
	FOREST28
	FOREST29
	FOREST30
	FOREST31
	FOREST32
	FOREST33
	FOREST34
	FOREST35
	FOREST36
	MEADOW37
	MEADOW38
	MEADOW39
	FOREST40
	STONE61
	STONE63
	OCEAN114
	MAX_TILE_AMOUNT // Has always to be the last enum
)

var TILE_DETAILS = [MAX_TILE_AMOUNT]TileDetail{
	{name: "NONE", tileName: "tile_000"},
	{name: "PATH0", tileName: "tile_000"},
	{name: "PATH1", tileName: "tile_001"},
	{name: "PATH2", tileName: "tile_002"},
	{name: "PATH3", tileName: "tile_003"},
	{name: "PATH4", tileName: "tile_004"},
	{name: "PATH5", tileName: "tile_005"},
	{name: "PATH6", tileName: "tile_006"},
	{name: "PATH7", tileName: "tile_007"},
	{name: "PATH8", tileName: "tile_008"},
	{name: "PATH9", tileName: "tile_009"},
	{name: "DRYLAND10", tileName: "tile_010"},
	{name: "DRYLAND11", tileName: "tile_011"},
	{name: "DRYLAND12", tileName: "tile_012"},
	{name: "DRYLAND13", tileName: "tile_013"},
	{name: "DRYLAND14", tileName: "tile_014"},
	{name: "DRYLAND15", tileName: "tile_015"},
	{name: "DRYLAND16", tileName: "tile_016"},
	{name: "WETLAND17", tileName: "tile_017"},
	{name: "WETLAND18", tileName: "tile_018"},
	{name: "WETLAND19", tileName: "tile_019"},
	{name: "WETLAND20", tileName: "tile_020"},
	{name: "WETLAND21", tileName: "tile_021"},
	{name: "MEADOW22", tileName: "tile_022"},
	{name: "MEADOW23", tileName: "tile_023"},
	{name: "MEADOW24", tileName: "tile_024"},
	{name: "FOREST25", tileName: "tile_025"},
	{name: "FOREST26", tileName: "tile_026"},
	{name: "FOREST27", tileName: "tile_027"},
	{name: "FOREST28", tileName: "tile_028"},
	{name: "FOREST29", tileName: "tile_029"},
	{name: "FOREST30", tileName: "tile_030"},
	{name: "FOREST31", tileName: "tile_031"},
	{name: "FOREST32", tileName: "tile_032"},
	{name: "FOREST33", tileName: "tile_033"},
	{name: "FOREST34", tileName: "tile_034"},
	{name: "FOREST35", tileName: "tile_035"},
	{name: "FOREST36", tileName: "tile_036"},
	{name: "MEADOW37", tileName: "tile_037"},
	{name: "MEADOW38", tileName: "tile_038"},
	{name: "MEADOW39", tileName: "tile_039"},
	{name: "FOREST40", tileName: "tile_040"},
	{name: "STONE61", tileName: "tile_061"},
	{name: "STONE63", tileName: "tile_063"},
	{name: "OCEAN114", tileName: "tile_114"},
}

func genMeadow(n float32) Tile {
	switch {
	case n < -0.5:
		return MEADOW22
	case n < 0:
		return MEADOW23
	case n < 0.25:
		return FOREST28
	case n < 0.5:
		return FOREST29
	case n < 0.75:
		return FOREST31
	default:
		return FOREST34
	}
}

func getFromTileArry(tiles []Tile, noise float32) Tile {
	// normalize to [0, 1]
	n := (float64(noise) + 1) / 2
	// Get tile index: round(n * (tiles.len -1))
	index := int(math.Round(n * float64(len(tiles)-1)))
	return tiles[index]
}

func NewTile(x, y float32, gctx *generation.Ctx) Tile {
	xnoise := x * config.NOISE_FREQUENCY
	ynoise := y * config.NOISE_FREQUENCY
	noise := gctx.TerrainGenerator.Eval(xnoise, ynoise)
	nd := gctx.TerrainGenerator.Eval(x*8, y*8)

	switch {
	case noise < -0.9:
		return OCEAN114
	case noise < -0.5:
		return getFromTileArry(Meadow, nd)
	case noise < -0.4:
		return getFromTileArry(append(Meadow, Dry_Wasteland...), nd)
	case noise < 0:
		return getFromTileArry(Dry_Wasteland, nd)
	case noise < 0.1:
		return getFromTileArry(append(Dry_Wasteland, Forest_Low...), nd)
	case noise < 0.5:
		return getFromTileArry(Forest_Low, nd)
	case noise < 0.6:
		return getFromTileArry(append(Forest_Low, Wet_Wasteland...), nd)
	case noise < 0.8:
		return getFromTileArry(Wet_Wasteland, nd)
	case noise < 0.9:
		return getFromTileArry(append(Wet_Wasteland, Forest_High...), nd)
	default:
		return getFromTileArry(Forest_High, nd)
	}
}

func (t Tile) GetDetails() *TileDetail {
	if t >= MAX_TILE_AMOUNT {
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
