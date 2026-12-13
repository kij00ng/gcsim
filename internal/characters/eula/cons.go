package eula

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

func (c *char) c4() {
	m := make([]float64, attributes.EndStatType)
	m[attributes.DmgP] = 0.25
	scaled := enemy.NewHPCondScratch()
	c.AddAttackMod(character.AttackMod{
		Base: modifier.NewBase("eula-c4", -1),
		Amount: func(atk *info.AttackEvent, t info.Target) []float64 {
			if atk.Info.Abil != burstLightfallAbil {
				return nil
			}
			return enemy.HPCondMod(m, scaled, enemy.HPCond(c.Core, t, 0.5, true))
		},
	})
}
