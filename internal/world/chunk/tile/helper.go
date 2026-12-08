package tile

import "math"

func getFromTileArry(tiles []Tile, noise float32) Tile {
	// normalize to [0, 1]
	n := (float64(noise) + 1) / 2
	// Get tile index: round(n * (tiles.len -1))
	index := int(math.Round(n * float64(len(tiles)-1)))
	return tiles[index]
}
