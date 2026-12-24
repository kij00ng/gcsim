package anastasya

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	accoladeDur   = 20 * 60
	accoladeAfter = 8 * 60
)

// a1: The Radiant Reign of Night. Party CRIT DMG +12% for 20s after E (Accolades). Sealed members' Accolades are
// divided among the members who are not Sealed until 8s after the Seal ends; without C1 the receivers' own
// Accolades are replaced by the shares. C1: Cryo ATK +15% / others EM +60, own Accolades kept, Anastasya's share
// x3. C4: all Accolade bonuses x1.3.
type a1State struct {
	honorUnits float64 // Accolades taken from the others at The Evernight Yields to Dawn
	selfUnits  float64 // Anastasya's own Accolades when she Seals herself
}

func (c *char) a1OnSkill() {
	if c.Base.Ascension < 1 {
		return
	}
	for _, x := range c.Core.Player.Chars() {
		x.AddStatus(accoladeKey, accoladeDur, true)
	}
}

func (c *char) a1OnSeal(self bool) {
	if c.Base.Ascension < 1 {
		return
	}
	if self {
		c.a1.selfUnits = 0
		if c.StatusIsActive(accoladeKey) {
			c.a1.selfUnits = 1
		}
		return
	}
	c.a1.honorUnits = 0
	for _, x := range c.Core.Player.Chars() {
		if x.Index() != c.Index() && x.StatusIsActive(accoladeKey) {
			c.a1.honorUnits++
		}
	}
}

func (c *char) accoladeUnits(x *character.CharWrapper) float64 {
	own := 0.0
	if x.StatusIsActive(accoladeKey) {
		own = 1
	}
	keep := 0.0
	if c.Base.Cons >= 1 {
		keep = own
	}
	f := c.Core.F
	honorWin := c.othersSealEnd >= 0 && f >= c.othersSealFrom && f < c.othersSealEnd+accoladeAfter
	selfWin := c.selfSealed || (c.selfSealEnd >= 0 && f < c.selfSealEnd+accoladeAfter)
	n := float64(len(c.Core.Player.Chars()))
	var u float64
	switch {
	case honorWin:
		if x.Index() == c.Index() {
			u = c.a1.honorUnits + keep
		}
	case selfWin && n > 1:
		if x.Index() != c.Index() {
			share := c.a1.selfUnits / (n - 1)
			if c.Base.Cons >= 1 {
				share *= 3
			}
			u = share + keep
		}
	default:
		u = own
	}
	if c.Base.Cons >= 4 {
		u *= 1.3
	}
	return u
}

func (c *char) a1Init() {
	if c.Base.Ascension < 1 {
		return
	}
	for _, x := range c.Core.Player.Chars() {
		this := x
		m := make([]float64, attributes.EndStatType)
		this.AddStatMod(character.StatMod{
			Base:         modifier.NewBase("anastasya-accolades", -1),
			AffectedStat: attributes.NoStat,
			Amount: func() []float64 {
				u := c.accoladeUnits(this)
				if u == 0 {
					return nil
				}
				m[attributes.CD] = 0.12 * u
				m[attributes.ATKP] = 0
				m[attributes.EM] = 0
				if c.Base.Cons >= 1 {
					if this.Base.Element == attributes.Cryo {
						m[attributes.ATKP] = 0.15 * u
					} else {
						m[attributes.EM] = 60 * u
					}
				}
				return m
			},
		})
	}
}

// a4: Lament for the Lost. Only the Stellar Swirl part is modeled: base reaction multiplier +10% (as Base DMG).
// Not modeled: Polestar Field buff growth / instant buff on Starlight Prism, vortices starting at Level 2.
func (c *char) a4Init() {
	if c.Base.Ascension < 4 {
		return
	}
	c.Core.Events.Subscribe(event.OnSpecialReactionContrib, func(args ...any) {
		atk := args[1].(*info.AttackEvent)
		if atk.Info.AttackTag != attacks.AttackTagReactionStellarSwirl {
			return
		}
		atk.Info.BaseDmgBonus += 0.1
	}, "anastasya-a4")
}
