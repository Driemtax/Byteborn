package tile

type TileDetail struct {
	name     string
	tileName string
}

func (td TileDetail) Abbreviation() string {
	return td.tileName
}

func (td TileDetail) TileName() string {
	return td.tileName
}
