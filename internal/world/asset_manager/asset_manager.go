package am

import (
	"embed"
	"fmt"
	"image"
	"io/fs"
	"path"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
)

//go:embed tiles/*
var tilesFS embed.FS
var tileImages map[string]*ebiten.Image

func init() {
	tilesMap, err := loadTiles()
	if err != nil {
		panic(err)
	}
	tileImages = tilesMap
}

type AssetManager struct{}

func NewAssetManager() *AssetManager {
	return &AssetManager{}
}

func (this *AssetManager) Get(name string) (*ebiten.Image, error) {
	image, ok := tileImages[name]
	if ok {
		return image, nil
	}
	return nil, fmt.Errorf("Image with name %s could not be found", name)
}

func loadTiles() (map[string]*ebiten.Image, error) {
	entries, err := fs.ReadDir(tilesFS, "tiles")
	if err != nil {
		return nil, err
	}

	tiles := make(map[string]*ebiten.Image)

	for _, e := range entries {
		if e.IsDir() {
			continue
		}

		name := e.Name()
		if strings.ToLower(path.Ext(name)) != ".png" {
			continue
		}

		f, err := tilesFS.Open(path.Join("tiles", name))
		if err != nil {
			return nil, err
		}

		img, _, err := image.Decode(f)
		f.Close()
		if err != nil {
			return nil, err
		}

		key := strings.TrimSuffix(name, path.Ext(name))
		tiles[key] = ebiten.NewImageFromImage(img)
	}

	return tiles, nil
}
