package vesna

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

// A1 (Disciplinary Action) is in blades.go.

// A4: in Radiance: Stellar Swirl, +6% ATK per Cryo/Anemo party member and +25 EM per other party member
// (x3 at C4).
func (c *char) a4Init() {
	if c.Base.Ascension < 4 {
		return
	}
	mult := 1.0
	if c.Base.Cons >= 4 {
		mult = 3
	}
	atk, em := 0.0, 0.0
	for _, x := range c.Core.Player.Chars() {
		switch x.Base.Element {
		case attributes.Cryo, attributes.Anemo:
			atk += 0.06 * mult
		default:
			em += 25 * mult
		}
	}
	c.a4Buff = newStats()
	c.a4Buff[attributes.ATKP] = atk
	c.a4Buff[attributes.EM] = em
	c.AddStatMod(character.StatMod{
		Base:         modifier.NewBase("vesna-a4", -1),
		AffectedStat: attributes.NoStat,
		Amount: func() []float64 {
			if !c.radiance() {
				return nil
			}
			return c.a4Buff
		},
	})
}
