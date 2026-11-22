package lohen

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	c2Key       = "lohen-evilsbane"
	c2Dur       = 4 * 60
	c2ICDKey    = "lohen-evilsbane-icd"
	c2ICD       = 4 * 60
	c2EMKey     = "lohen-c2-em"
	c2EMDur     = 8 * 60
	c4RefundKey = "lohen-c4-refund"
	c4RefundDur = 15 * 60
	c4Energy    = 15
	c6ExtendKey = "lohen-c6-extend"
	c6ICDKey    = "lohen-c6-icd"
	c6ICD       = 7 * 60
	c6Extend    = 75 // 1.25s
)

// C1 (Will to Win max x3, party gain x5) is in will.go / lohen.go.

func (c *char) c2Init() {
	if c.Base.Cons < 2 {
		return
	}
	c.c2Buff = make([]float64, attributes.EndStatType)
	c.c2Buff[attributes.EM] = 200
}

// c2OnSpend: after Etched Into Bone and Soul hits or the burst is unleashed in Masterstroke, gain
// Evilsbane Blade for 4s (gainable once every 4s).
func (c *char) c2OnSpend() {
	if c.Base.Cons < 2 || c.StatusIsActive(c2ICDKey) {
		return
	}
	c.AddStatus(c2ICDKey, c2ICD, true)
	c.AddStatus(c2Key, c2Dur, true)
}

// c2CB: the next Masterstroke NA/CA hit with Evilsbane Blade follows up with a 500% ATK AoE Cryo strike and
// gives the other party members 200 EM for 8s.
func (c *char) c2CB() info.AttackCBFunc {
	if c.Base.Cons < 2 {
		return nil
	}
	return func(a info.AttackCB) {
		if a.Target.Type() != info.TargettableEnemy || !c.StatusIsActive(c2Key) || !c.inMasterstroke() {
			return
		}
		c.DeleteStatus(c2Key)
		ai := info.AttackInfo{
			ActorIndex: c.Index(),
			Abil:       "Evilsbane Blade (C2)",
			AttackTag:  attacks.AttackTagNone,
			ICDTag:     attacks.ICDTagNone,
			ICDGroup:   attacks.ICDGroupDefault,
			StrikeType: attacks.StrikeTypeDefault,
			Element:    attributes.Cryo,
			Durability: 25,
			Mult:       5,
		}
		c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(a.Target, nil, 4), 0, 1)
		for _, x := range c.Core.Player.Chars() {
			if x.Index() == c.Index() {
				continue
			}
			x.AddStatMod(character.StatMod{
				Base:         modifier.NewBaseWithHitlag(c2EMKey, c2EMDur),
				AffectedStat: attributes.EM,
				Amount:       func() []float64 { return c.c2Buff },
			})
		}
	}
}

// c4OnEnter: entering Masterstroke restores 15 Energy, or arms a 15 Energy refund for the next burst
// within 15s when Energy is already full.
func (c *char) c4OnEnter() {
	if c.Base.Cons < 4 {
		return
	}
	if c.Energy < c.EnergyMax {
		c.AddEnergy("lohen-c4", c4Energy)
		return
	}
	c.AddStatus(c4RefundKey, c4RefundDur, false)
}

func (c *char) c4OnBurst() {
	if c.Base.Cons < 4 || !c.StatusIsActive(c4RefundKey) {
		return
	}
	c.DeleteStatus(c4RefundKey)
	c.QueueCharTask(func() { c.AddEnergy("lohen-c4-refund", c4Energy) }, burstEnergyDel+1)
}

// c6OnSpend: Joy is maxed out, and the next Etched Into Bone and Soul hit extends Masterstroke by 1.25s
// (once every 7s). Will to Win is not consumed (handled by the callers).
func (c *char) c6OnSpend(fromRaid bool) {
	if c.Base.Cons < 6 || !c.inMasterstroke() {
		return
	}
	if fromRaid && c.StatusIsActive(c6ExtendKey) && !c.StatusIsActive(c6ICDKey) {
		c.DeleteStatus(c6ExtendKey)
		c.AddStatus(c6ICDKey, c6ICD, false)
		c.ExtendStatus(masterKey, c6Extend)
	}
	if c.raidCount < c.raidMax {
		c.joy = joyMax
	}
	c.AddStatus(c6ExtendKey, masterDur, false)
}
