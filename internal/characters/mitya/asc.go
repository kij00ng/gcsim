package mitya

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	a1Dur       = 15 * 60
	a1MaxStacks = 4
)

// Explosive Reagent (4th ascension passive, game data): beacon duration 10s (beacons.go); CRIT Rate +5% for 15s per
// beacon created, max 4 stacks. (Kept under the a1 names; the gate is Ascension 4.)
func (c *char) a1Init() {
	if c.Base.Ascension < 4 {
		return
	}
	c.a1Buff = make([]float64, attributes.EndStatType)
	c.AddStatMod(character.StatMod{
		Base:         modifier.NewBase("mitya-a1", -1),
		AffectedStat: attributes.CR,
		Amount: func() []float64 {
			n := 0
			for _, e := range c.a1Stacks {
				if e > c.Core.F {
					n++
				}
			}
			if n == 0 {
				return nil
			}
			c.a1Buff[attributes.CR] = 0.05 * float64(min(n, a1MaxStacks))
			return c.a1Buff
		},
	})
}

func (c *char) a1OnBeacon() {
	if c.Base.Ascension < 4 {
		return
	}
	live := c.a1Stacks[:0]
	for _, e := range c.a1Stacks {
		if e > c.Core.F {
			live = append(live, e)
		}
	}
	c.a1Stacks = append(live, c.Core.F+a1Dur)
	if len(c.a1Stacks) > a1MaxStacks {
		c.a1Stacks = c.a1Stacks[len(c.a1Stacks)-a1MaxStacks:]
	}
}

// Baseline Stress Test (1st ascension passive, game data): with a Steady State core, party members gain 30 EM per
// beacon Mitya carries. (The Overloaded effect, 6s of beacon generation after a Stellar-Conduct, is in beacons.go.)
// (Kept under the a4 names; the gate is Ascension 1.)
func (c *char) a4Init() {
	if c.Base.Ascension < 1 {
		return
	}
	c.a4Buff = make([]float64, attributes.EndStatType)
	for _, x := range c.Core.Player.Chars() {
		x.AddStatMod(character.StatMod{
			Base:         modifier.NewBase("mitya-a4", -1),
			AffectedStat: attributes.EM,
			Amount: func() []float64 {
				if c.core != coreSteady {
					return nil
				}
				n := c.beaconCount()
				if n == 0 {
					return nil
				}
				c.a4Buff[attributes.EM] = 30 * float64(n)
				return c.a4Buff
			},
		})
	}
}
