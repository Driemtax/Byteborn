package tile

import "image/color"

type TileDetail struct {
	name     string
	tileName string
	color    color.RGBA
}

func (td TileDetail) Abbreviation() string {
	return td.tileName
}

func (td TileDetail) TileName() string {
	return td.tileName
}

func (td TileDetail) Color() color.RGBA {
	return td.color
}
