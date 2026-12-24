package anastasya

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/reactable"
)

const (
	sscLabel = " (Stellar-Conduct)"
	sswLabel = " (Stellar Swirl)"
)

func (c *char) radianceSSC() bool { return c.StatusIsActive(reactable.PolestarFieldKey) }
func (c *char) radianceSSW() bool { return c.StatusIsActive(reactable.RadianceSwirlKey) }

// glimmer returns the Stellar Glimmer version of a hit when Anastasya is in a Radiance state (Polestar Field
// first, then the 8s after a Stellar Swirl).
func (c *char) glimmer(abil string, ssc, ssw float64) (info.AttackInfo, bool) {
	switch {
	case c.radianceSSC():
		return c.stellarAI(abil, ssc, attacks.AttackTagDirectStellarConduct), true
	case c.radianceSSW():
		return c.stellarAI(abil, ssw, attacks.AttackTagDirectStellarSwirl), true
	}
	return info.AttackInfo{}, false
}

// sscOrGlimmer: hits that are Stellar-Conduct DMG outside Radiance and the matching Stellar Glimmer inside it.
func (c *char) sscOrGlimmer(abil string, ssc, ssw float64) info.AttackInfo {
	if ai, ok := c.glimmer(abil, ssc, ssw); ok {
		return ai
	}
	return c.stellarAI(abil, ssc, attacks.AttackTagDirectStellarConduct)
}

func (c *char) stellarAI(abil string, mult float64, tag attacks.AttackTag) info.AttackInfo {
	label := sscLabel
	if tag == attacks.AttackTagDirectStellarSwirl {
		label = sswLabel
	}
	return info.AttackInfo{
		ActorIndex:       c.Index(),
		Abil:             abil + label,
		AttackTag:        tag,
		ICDTag:           attacks.ICDTagNone,
		ICDGroup:         attacks.ICDGroupDefault,
		StrikeType:       attacks.StrikeTypeDefault,
		Element:          attributes.Cryo,
		Mult:             mult,
		IgnoreDefPercent: 1,
	}
}

// stellarInit: Stellar Jubilee: Immaculate Return. Superconduct -> Stellar-Conduct, Cryo Swirl -> Stellar Swirl;
// Stellar-Conduct and Stellar Swirl Base DMG +0.7% per 100 ATK (max 14%).
func (c *char) stellarInit() {
	c.Core.Flags.Custom[reactable.StellarConductEnableKey] = 1
	c.Core.Flags.Custom[reactable.StellarSwirlEnableKey] = 1
	bonus := func() float64 { return min(c.TotalAtk()/100*0.007, 0.14) }
	c.Core.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		atk := args[1].(*info.AttackEvent)
		if !atk.Info.AttackTag.IsStellarDirect() {
			return
		}
		atk.Info.BaseDmgBonus += bonus()
	}, "anastasya-stellar-base")
	c.Core.Events.Subscribe(event.OnSpecialReactionContrib, func(args ...any) {
		atk := args[1].(*info.AttackEvent)
		if atk.Info.AttackTag != attacks.AttackTagReactionStellarSwirl {
			return
		}
		atk.Info.BaseDmgBonus += bonus()
	}, "anastasya-stellar-base-reaction")
}
