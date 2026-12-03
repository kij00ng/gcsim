package vesna

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

const (
	attacksDirectSSw = attacks.AttackTagDirectStellarSwirl
	attacksReactSSw  = attacks.AttackTagReactionStellarSwirl
	discKey          = "vesna-discipline"
	discDur          = 20 * 60
	discMax          = 6
	pinionDelay      = 25 // measured: Charged Attack press -> essence gained ~53f (hitmark 28 + 25)
	pinionRadius     = 0.6
)

// blade queues a Spirit Blade hit. In Radiance: Stellar Swirl it deals Stellar Swirl DMG (direct reaction
// DMG that ignores DEF) using the Stellar Swirl multiplier.
func (c *char) blade(abil string, mult, sswMult float64, tag attacks.AttackTag, radius float64, delay int) {
	c.QueueCharTask(func() {
		disc := 1.0
		if c.Base.Ascension >= 1 {
			disc += 0.1 * float64(c.discStacks())
		}
		ai := info.AttackInfo{
			ActorIndex: c.Index(),
			Abil:       abil,
			AttackTag:  tag,
			ICDTag:     attacks.ICDTagVesnaSword,
			ICDGroup:   attacks.ICDGroupDefault,
			StrikeType: attacks.StrikeTypeSlash,
			Element:    attributes.Anemo,
			Durability: 25,
			Mult:       mult * disc,
		}
		if c.radiance() {
			ai.Abil += " (Stellar Swirl)"
			ai.AttackTag = attacks.AttackTagDirectStellarSwirl
			ai.ICDTag = attacks.ICDTagNone
			ai.Durability = 0
			ai.IgnoreDefPercent = 1
			ai.Mult = sswMult * disc
		}
		c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.PrimaryTarget(), nil, radius), 0, 0,
			c.particleCB)
	}, delay)
}

// pinionCB: while Armed for Action, each Normal/Charged/Plunging Attack summons Wind Pinions (n of them) that
// perform a Coordinated Attack and restore Sword Essence when they hit.
// Measured (YouTube fgOjt-_BLPw, 60fps, essence pips on the skill icon): after a Windborne Sword empties the
// essence, the next sword becomes usable only after the second Charged Attack, every time (3 repeats), so one
// Charged Attack restores exactly half a use (15). Guides list the 3rd/6th Normal and Charged/Plunging Attacks
// as summoning two pinions.
func (c *char) pinionCB(n int) info.AttackCBFunc {
	if !c.armed() {
		return nil
	}
	done := false
	return func(a info.AttackCB) {
		if done || a.Target.Type() != info.TargettableEnemy {
			return
		}
		done = true
		for i := 0; i < n; i++ {
			c.summonPinion()
		}
	}
}

func (c *char) summonPinion() {
	src := c.armedSrc
	c.Core.Tasks.Add(func() {
		if c.armed() && c.armedSrc == src {
			c.addEssence("wind-pinion", essencePinion)
		}
	}, pinionDelay)
	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       "Wind Pinion",
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagVesnaSword,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Anemo,
		Durability: 25,
		Mult:       pinion[c.TalentLvlSkill()],
	}
	c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.PrimaryTarget(), nil, pinionRadius), pinionDelay, pinionDelay)
}

// Disciplinary Action (A1): 20s stacks, max 6, independent durations.
func (c *char) addDisc(n int) {
	if c.Base.Ascension < 1 {
		return
	}
	f := c.Core.F
	live := c.disc[:0]
	for _, e := range c.disc {
		if e > f {
			live = append(live, e)
		}
	}
	c.disc = live
	for i := 0; i < n; i++ {
		if len(c.disc) >= discMax {
			// replace the oldest stack
			c.disc = c.disc[1:]
		}
		c.disc = append(c.disc, f+discDur)
	}
}

func (c *char) discStacks() int {
	n := 0
	for _, e := range c.disc {
		if e > c.Core.F {
			n++
		}
	}
	return n
}
