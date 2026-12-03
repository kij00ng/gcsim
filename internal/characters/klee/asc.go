package klee

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

const (
	a1IcdKey     = "a1-icd"
	maxSparks    = 3
	badgeDur     = 20 * 60
	badgeNAKey   = "klee-badge-na"
	badgeSkKey   = "klee-badge-skill"
	badgeBurstKy = "klee-badge-burst"
)

// Pounding Surprise (6.2): when Jumpy Dumpty and Normal Attacks deal DMG, 50% chance to gain an Explosive Spark.
// Using Jumpy Dumpty or Sparks 'n' Splash also grants 1. Klee can hold up to 3. While holding one, her Charged
// Attack consumes 1 to perform Boom-Boom Strike: no Stamina, 50% increased DMG.
// The 5s gain cooldown is the older datamined hidden ICD, kept (the new text does not say otherwise).
func (c *char) makeA1CB() info.AttackCBFunc {
	if c.Base.Ascension < 1 {
		return nil
	}
	return func(a info.AttackCB) {
		if c.StatusIsActive(a1IcdKey) {
			return
		}
		if c.Core.Rand.Float64() < 0.5 {
			return
		}
		c.AddStatus(a1IcdKey, 60*5, true)
		c.addSpark("a1-hit")
	}
}

func (c *char) addSpark(src string) {
	if c.Base.Ascension < 1 || c.sparks >= maxSparks {
		return
	}
	c.sparks++
	c.Core.Log.NewEvent("klee gains explosive spark", glog.LogCharacterEvent, c.Index()).Write("src", src).Write("sparks", c.sparks)
}

// useSpark consumes a spark (C6 Hexerei: 50% chance it is not consumed). Returns false when none is held.
func (c *char) useSpark() bool {
	if c.sparks <= 0 {
		return false
	}
	if c.Base.Cons >= 6 && c.hexActive() && c.Core.Rand.Float64() < 0.5 {
		return true
	}
	c.sparks--
	return true
}

// hexActive: Klee is Hexerei and the party has at least 2 Hexerei characters (Hexerei: Secret Rite).
func (c *char) hexActive() bool {
	return c.IsHexerei && c.Core.Player.GetHexereiCount() >= 2
}

// badgeCB: Witch's Eve Rite: Sparkborne Magic. Dealing DMG with a Normal Attack, Elemental Skill or Elemental
// Burst grants 1 Boom Badge of that type (20s, own timer).
func (c *char) badgeCB(key string) info.AttackCBFunc {
	return func(a info.AttackCB) {
		if a.Target.Type() != info.TargettableEnemy || !c.hexActive() {
			return
		}
		c.AddStatus(key, badgeDur, true)
	}
}

// boomFactor: with 1/2/3 Boom Badges, Boom-Boom Strike deals 115%/130%/150% of its original DMG.
func (c *char) boomFactor() float64 {
	if !c.hexActive() {
		return 1
	}
	n := 0
	for _, k := range []string{badgeNAKey, badgeSkKey, badgeBurstKy} {
		if c.StatusIsActive(k) {
			n++
		}
	}
	return []float64{1, 1.15, 1.3, 1.5}[n]
}

// extraBoomStrike: an additional attack equivalent to Boom-Boom Strike (Hexerei A1 / C6).
func (c *char) extraBoomStrike(delay int) {
	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       "Boom-Boom Strike (Extra)",
		AttackTag:  attacks.AttackTagExtra,
		ICDTag:     attacks.ICDTagNone,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeBlunt,
		PoiseDMG:   180,
		Element:    attributes.Pyro,
		Durability: 25,
		Mult:       charge[c.TalentLvlAttack()] * c.boomFactor(),
	}
	snap := c.Snapshot(&ai)
	snap.Stats[attributes.DmgP] += .50
	c.Core.QueueAttackWithSnap(ai, snap, combat.NewCircleHit(c.Core.Combat.Player(), c.Core.Combat.PrimaryTarget(), nil, 3),
		delay, c.makeA4CB())
}

const a4ICDKey = "klee-a4-icd"

// When Klee's Charged Attack results in a CRIT Hit, all party members gain 2 Elemental Energy.
func (c *char) makeA4CB() info.AttackCBFunc {
	if c.Base.Ascension < 4 {
		return nil
	}
	return func(a info.AttackCB) {
		if a.Target.Type() != info.TargettableEnemy {
			return
		}
		if !a.IsCrit {
			return
		}
		if c.StatusIsActive(a4ICDKey) {
			return
		}
		c.AddStatus(a4ICDKey, 0.6*60, true)
		for _, x := range c.Core.Player.Chars() {
			x.AddEnergy("klee-a4", 2)
		}
	}
}
