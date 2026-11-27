package npc

import (
	"github.com/Driemtax/Byteborn/internal/entity"
	"github.com/Driemtax/Byteborn/pkg/bricks"
	"github.com/Driemtax/Byteborn/pkg/types"
	"github.com/Driemtax/Byteborn/pkg/util"
)

type Penguin struct {
	entity.Base
	name string
}

func (p *Penguin) GetName() string {
	return p.name
}

func NewPenguin(name string) *Penguin {
	pen := &Penguin{
		Base: entity.NewEntity(),
		name: name,
	}

	pen.SpriteSheet = util.LoadAsset("assets/penguin.png")
	pen.Pos = types.NewVector2D((entity.WIDTH/2)-128, entity.HEIGHT/2)
	pen.LookDirection = int(entity.RIGHT)

	return pen
}

func (p *Penguin) Update(targetPos types.Vector2D) {
	// First update animation count and look direction
	p.UpdateAC()
	p.UpdateLookDirection()

	p.IsMoving = false

	// Choose functionality from util pool
	bricks.MoveToTargetWithRange(&p.Base, targetPos, 64.0)
}
