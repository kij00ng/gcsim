package danica

import (
	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
	"github.com/genshinsim/gcsim/pkg/reactable"
)

// Measured on 75 bursts in 12 release videos: the HUD returns 99-100f after the press and the first hit lands
// at 102f, then +8, +17, +31, +62 (damage log). Everything opens together at 101-102f: the special skill was used from
// 102f, the first Normal Attack hit fits a start at 100-104f, and the party list lights up at 101f (the quickest real
// swaps: 104, 104, 105, 106f). The remaining hits still land after a swap. No dash or jump was seen (ESTIMATE: same).
// A Will to Purge right after the Burst takes about 10f longer than usual (70-71f to the next one, 82-85f to swap),
// which is the hitlag of the remaining hits: the halt times are the ones of KQM's kqmsim (AGPLv3). The first hit's is
// left out, as it lands on the frame the Burst can be cancelled.
//
// Ability config: hits 1, 3 and 5 apply Electro without ICD, hits 2 and 4 apply none.
var (
	burstFrames    []int
	burstHitmarks  = []int{102, 110, 119, 133, 164}
	burstHaltTimes = []float64{0, 0.02, 0.02, 0.03, 0.06}
	burstGauge     = []info.Durability{25, 0, 25, 0, 25}
)

const burstDur = 20 * 60

func init() {
	burstFrames = frames.InitAbilSlice(102)
}

func (c *char) radiance() bool { return c.StatusIsActive(reactable.PolestarFieldKey) }

func (c *char) Burst(p map[string]int) (action.Info, error) {
	tl := c.TalentLvlBurst()
	c.AddStatus(burstBuffKey, burstDur, false)
	c.riteFill = true
	for i, hm := range burstHitmarks {
		ai := info.AttackInfo{
			ActorIndex: c.Index(),
			Abil:       "Rite to Cleanse the World",
			AttackTag:  attacks.AttackTagElementalBurst,
			ICDTag:     attacks.ICDTagNone,
			ICDGroup:   attacks.ICDGroupDefault,
			StrikeType: attacks.StrikeTypeBlunt,
			PoiseDMG:   100,
			Element:    attributes.Electro,
			Durability: burstGauge[i],
			Mult:       burstMid[tl],

			HitlagFactor:     0.01,
			HitlagHaltFrames: burstHaltTimes[i] * 60,
		}
		var ssc float64
		switch i {
		case 0:
			ai.Mult = burstFirst[tl]
			ssc = burstFirstSSC[tl]
		case 4:
			ai.Mult = burstLast[tl]
			ssc = burstLastSSC[tl]
		}
		ap := combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 7)
		if ssc > 0 {
			// the Radiance counts when the hit lands, before its own Electro
			c.Core.Tasks.Add(func() {
				if c.radiance() {
					c.Core.QueueAttack(c.sscAI("Rite to Cleanse the World", ssc), ap, 0, 2)
				}
			}, hm)
		}
		c.Core.QueueAttack(ai, ap, hm, hm)
	}
	c.riteBuff()
	c.SetCD(action.ActionBurst, 18*60)
	c.ConsumeEnergy(5)
	return action.Info{
		Frames:          frames.NewAbilFunc(burstFrames),
		AnimationLength: burstFrames[action.InvalidAction],
		CanQueueAfter:   burstFrames[action.ActionSkill], // earliest cancel
		State:           action.BurstState,
	}, nil
}

// rite: the enhancements last for 20s from the cast and only work during the Radiance.
func (c *char) rite() bool { return c.StatusIsActive(burstBuffKey) && c.radiance() }

// fillWill: the Rite fills the Will once per Burst, as soon as Danica is a Cleaner in the Radiance.
func (c *char) fillWill() {
	if c.riteFill && c.form == formCleaner && c.rite() {
		c.riteFill = false
		c.will = willMax
	}
}

// riteBuff: Royal Guard raises party ATK. Cleaner fills Will (fillWill) and raises Will to Purge DMG (purge()).
func (c *char) riteBuff() {
	guardMult := 1.0
	if c.Base.Cons >= 1 {
		guardMult = 2
	}
	tl := c.TalentLvlBurst()
	for _, x := range c.Core.Player.Chars() {
		m := make([]float64, attributes.EndStatType)
		x.AddStatMod(character.StatMod{
			Base:         modifier.NewBase("danica-rite-atk", burstDur),
			AffectedStat: attributes.ATK,
			Extra:        true,
			Amount: func() []float64 {
				if !c.inGuard() || !c.rite() {
					return nil
				}
				m[attributes.ATK] = min(burstAtkRatio[tl]*c.baseAtk(), burstAtkMax[tl]) * guardMult
				return m
			},
		})
	}
}

// baseAtk: Danica ATK without "extra" buffs (avoids feeding the Rite ATK buff back into itself).
func (c *char) baseAtk() float64 {
	return c.SelectStat(true, attributes.BaseATK, attributes.ATKP, attributes.ATK).TotalATK()
}
