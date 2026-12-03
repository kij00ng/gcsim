package klee

import (
	tmpl "github.com/genshinsim/gcsim/internal/template/character"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
)

type char struct {
	*tmpl.Character
	c1Chance float64
	sparks   int // Explosive Sparks held (max 3)
}

func NewChar(s *core.Core, w *character.CharWrapper, p info.CharacterProfile) error {
	c := char{}
	c.Character = tmpl.NewWithWrapper(s, w)

	c.EnergyMax = 60
	c.NormalHitNum = normalHitNum
	c.SkillCon = 3
	c.BurstCon = 5

	c.SetNumCharges(action.ActionSkill, 2)

	// Witch's Homework: Of Leaves That Spark (Hexerei). On by default, hexerei=0 turns it off.
	hex, ok := p.Params["hexerei"]
	if !ok {
		hex = 1
	}
	c.IsHexerei = hex != 0

	w.Character = &c

	return nil
}

func (c *char) Init() error {
	c.onExitField()
	return nil
}

// ResetNormalCounter: Hexerei: Secret Rite: during Sparks 'n' Splash the Normal Attack sequence does not reset.
func (c *char) ResetNormalCounter() {
	if c.hexActive() && c.Core.Status.Duration("kleeq") > 0 {
		return
	}
	c.Character.ResetNormalCounter()
}

func (c *char) ActionStam(a action.Action, p map[string]int) float64 {
	if a == action.ActionCharge {
		if c.sparks > 0 {
			return 0
		}
		return 50
	}
	return c.Character.ActionStam(a, p)
}
