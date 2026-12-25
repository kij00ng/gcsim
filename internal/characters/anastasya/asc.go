package anastasya

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
	"github.com/genshinsim/gcsim/pkg/reactable"
)

const (
	accoladeDur   = 20 * 60
	accoladeAfter = 8 * 60
)

// a1: The Radiant Reign of Night. Party CRIT DMG +12% for 20s after E (Accolades). From the start of a member's
// Seal until 8s after it ends, that member's Accolades are divided equally among the members without such a window,
// on top of the ones they already have. C1: a Cryo member's Accolades give ATK +15%, others' EM +60, also to the
// members they are shared with (footage: Anastasya gets EM from a Sealed Electro member); the Sealed members keep theirs,
// Anastasya's share x3. C4: all Accolade bonuses x1.3.
func (c *char) a1OnSkill() {
	if c.Base.Ascension < 1 {
		return
	}
	for _, x := range c.Core.Player.Chars() {
		x.AddStatus(accoladeKey, accoladeDur, true)
	}
}

// accoladesShared: x's Accolades are divided among the others.
func (c *char) accoladesShared(x *character.CharWrapper) bool {
	end := c.sealEnd[x.Index()]
	return x.Sealed || (end >= 0 && c.Core.F < end+accoladeAfter)
}

// accoladeUnits: x's Accolades, and how many of them were given by Cryo members (C1 follows the giver's element).
func (c *char) accoladeUnits(x *character.CharWrapper) (total, cryo float64) {
	add := func(o *character.CharWrapper, u float64) {
		total += u
		if o.Base.Element == attributes.Cryo {
			cryo += u
		}
	}
	shared := c.accoladesShared(x)
	if x.StatusIsActive(accoladeKey) && (!shared || c.Base.Cons >= 1) {
		add(x, 1)
	}
	if !shared {
		all := c.c6AllUnits && x.Index() == c.Index()
		receivers := 0.0
		for _, o := range c.Core.Player.Chars() {
			if !c.accoladesShared(o) {
				receivers++
			}
		}
		if all {
			receivers = 1
		}
		for _, o := range c.Core.Player.Chars() {
			if o.Index() == x.Index() || !o.StatusIsActive(accoladeKey) {
				continue
			}
			switch {
			case !c.accoladesShared(o):
				if all {
					add(o, 1)
				}
			case o.Index() == c.Index() && c.Base.Cons >= 1:
				add(o, 3/receivers)
			default:
				add(o, 1/receivers)
			}
		}
	}
	if c.Base.Cons >= 4 {
		total *= 1.3
		cryo *= 1.3
	}
	return total, cryo
}

func (c *char) a1Init() {
	if c.Base.Ascension < 1 {
		return
	}
	for _, x := range c.Core.Player.Chars() {
		this := x
		m := make([]float64, attributes.EndStatType)
		this.AddStatMod(character.StatMod{
			Base:         modifier.NewBase("anastasya-a1", -1),
			AffectedStat: attributes.NoStat,
			Amount: func() []float64 {
				u, cryo := c.accoladeUnits(this)
				if u == 0 {
					return nil
				}
				m[attributes.CD] = 0.12 * u
				m[attributes.ATKP] = 0
				m[attributes.EM] = 0
				if c.Base.Cons >= 1 {
					m[attributes.ATKP] = 0.15 * cryo
					m[attributes.EM] = 60 * (u - cryo)
				}
				return m
			},
		})
	}
}

// a4: Lament for the Lost. Polestar Fields: one more buff stack, also at the moment the field is created. Stellar
// Swirl: reaction multiplier +10%, new vortices start at Level 2 (once per second).
func (c *char) a4Init() {
	if c.Base.Ascension < 4 {
		return
	}
	c.Core.Flags.Custom[reactable.PolestarFieldBonusStacksKey] = 1
	c.Core.Flags.Custom[reactable.StellarSwirlBonusMultKey] = 0.1
	c.Core.Flags.Custom[reactable.SswInstantLevelKey] = 1
}
