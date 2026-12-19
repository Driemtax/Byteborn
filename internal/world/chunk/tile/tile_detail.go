package tile

type TileDetail struct {
	displayName string
	assetKey    string
}

func (this TileDetail) GetDisplayName() string {
	return this.displayName
}

func (this TileDetail) GetAssetKey() string {
	return this.assetKey
}
