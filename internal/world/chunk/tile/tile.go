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
	{displayName: "NONE", assetKey: "tile_000"},
	{displayName: "PATH0", assetKey: "tile_000"},
	{displayName: "PATH1", assetKey: "tile_001"},
	{displayName: "PATH2", assetKey: "tile_002"},
	{displayName: "PATH3", assetKey: "tile_003"},
	{displayName: "PATH4", assetKey: "tile_004"},
	{displayName: "PATH5", assetKey: "tile_005"},
	{displayName: "PATH6", assetKey: "tile_006"},
	{displayName: "PATH7", assetKey: "tile_007"},
	{displayName: "PATH8", assetKey: "tile_008"},
	{displayName: "PATH9", assetKey: "tile_009"},
	{displayName: "DRYLAND10", assetKey: "tile_010"},
	{displayName: "DRYLAND11", assetKey: "tile_011"},
	{displayName: "DRYLAND12", assetKey: "tile_012"},
	{displayName: "DRYLAND13", assetKey: "tile_013"},
	{displayName: "DRYLAND14", assetKey: "tile_014"},
	{displayName: "DRYLAND15", assetKey: "tile_015"},
	{displayName: "DRYLAND16", assetKey: "tile_016"},
	{displayName: "WETLAND17", assetKey: "tile_017"},
	{displayName: "WETLAND18", assetKey: "tile_018"},
	{displayName: "WETLAND19", assetKey: "tile_019"},
	{displayName: "WETLAND20", assetKey: "tile_020"},
	{displayName: "WETLAND21", assetKey: "tile_021"},
	{displayName: "MEADOW22", assetKey: "tile_022"},
	{displayName: "MEADOW23", assetKey: "tile_023"},
	{displayName: "MEADOW24", assetKey: "tile_024"},
	{displayName: "FOREST25", assetKey: "tile_025"},
	{displayName: "FOREST26", assetKey: "tile_026"},
	{displayName: "FOREST27", assetKey: "tile_027"},
	{displayName: "FOREST28", assetKey: "tile_028"},
	{displayName: "FOREST29", assetKey: "tile_029"},
	{displayName: "FOREST30", assetKey: "tile_030"},
	{displayName: "FOREST31", assetKey: "tile_031"},
	{displayName: "FOREST32", assetKey: "tile_032"},
	{displayName: "FOREST33", assetKey: "tile_033"},
	{displayName: "FOREST34", assetKey: "tile_034"},
	{displayName: "FOREST35", assetKey: "tile_035"},
	{displayName: "FOREST36", assetKey: "tile_036"},
	{displayName: "MEADOW37", assetKey: "tile_037"},
	{displayName: "MEADOW38", assetKey: "tile_038"},
	{displayName: "MEADOW39", assetKey: "tile_039"},
	{displayName: "FOREST40", assetKey: "tile_040"},
	{displayName: "STONE61", assetKey: "tile_061"},
	{displayName: "STONE63", assetKey: "tile_063"},
	{displayName: "OCEAN114", assetKey: "tile_114"},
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
