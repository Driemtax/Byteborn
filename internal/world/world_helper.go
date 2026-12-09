package world

import (
	"math"

	"github.com/Driemtax/Byteborn/internal/config"
	"github.com/Driemtax/Byteborn/pkg/types"
	"github.com/Driemtax/Byteborn/pkg/util"
)

// Computes the currently visible screen boundaries
func visibleWorldBounds(cameraPos types.Vec2, screenWidth, screenHeight float64) (types.Vec2, types.Vec2) {
	screenCorners := [...]types.Vec2{
		{},
		{X: screenWidth},
		{Y: screenHeight},
		{X: screenWidth, Y: screenHeight},
	}
	min := types.Vec2{X: math.Inf(1), Y: math.Inf(1)}
	max := types.Vec2{X: math.Inf(-1), Y: math.Inf(-1)}

	for _, corner := range screenCorners {
		worldPos := cameraPos.Add(isoUnproject(corner.X, corner.Y))
		min.X = math.Min(min.X, worldPos.X)
		min.Y = math.Min(min.Y, worldPos.Y)
		max.X = math.Max(max.X, worldPos.X)
		max.Y = math.Max(max.Y, worldPos.Y)
	}
	return min, max
}

// Converts the Screen Coordinates from the projection
// back to grid coordinates
func isoUnproject(screenX, screenY float64) types.Vec2 {
	tileX := (screenX/float64(config.TILE_WIDTH_HALF) + screenY/float64(config.TILE_HEIGHT_HALF)) / 2
	tileY := (screenY/float64(config.TILE_HEIGHT_HALF) - screenX/float64(config.TILE_WIDTH_HALF)) / 2
	return types.NewVec2(
		tileX*float64(config.TILE_SIZE),
		tileY*float64(config.TILE_SIZE),
	)
}

// Clamp the camera to the world boundaries
func (this *World) clampCamera(cameraPos types.Vec2) types.Vec2 {
	return util.Clamp(
		cameraPos,
		0,
		0,
		this.maxWorldSize-config.WINDOW_WIDTH,
		this.maxWorldSize-config.WINDOW_HEIGHT,
	)
}
