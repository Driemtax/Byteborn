package bricks

import (
	"github.com/Driemtax/Byteborn/internal/entity"
	iso "github.com/Driemtax/Byteborn/pkg/isometric"
	"github.com/Driemtax/Byteborn/pkg/types"
)

// Available Bricks for NPC Movement
// || Name || Description ||
// || MoveToTargetWithRange || Move to a target until a given range

// This function moves the npc to a given target while holding a minimum distance to the target. The NPC also moves if the
// target does not until it reaches minRange.
func MoveToTargetWithRange(e *entity.Base, targetPos types.Vector2D, minRange float64) error {
	var err error = nil

	difference := targetPos.Sub(e.Pos)
	goalDifferenceToPlayer := minRange
	absoluteDistanceToPlayer := difference.Absolute()

	dir := types.NewVector2D(0, 0)
	// if x is negative we go to the left
	if difference.X < 0 && absoluteDistanceToPlayer.X >= goalDifferenceToPlayer {
		dir = iso.LEFT
		// if x is positive we go to the right
	} else if difference.X > 0 && absoluteDistanceToPlayer.X >= goalDifferenceToPlayer {
		dir = iso.RIGHT
	}

	// same for y
	// go up
	if difference.Y < 0 && absoluteDistanceToPlayer.Y >= goalDifferenceToPlayer {
		dir = iso.UP
		// go down
	} else if difference.Y > 0 && absoluteDistanceToPlayer.Y >= goalDifferenceToPlayer {
		dir = iso.DOWN
	}

	if dir.LengthSq() > 0 {
		e.IsMoving = true
		e.LastDirection = dir
	}

	err = e.Move(dir)

	return err
}
