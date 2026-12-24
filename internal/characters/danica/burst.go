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

// Measured: press to first hit 106f (cutscene included), then +8, +17, +31, +62; the special skill can follow 4f
// after the last hit. ESTIMATE: the other cancels.
var (
	burstFrames   []int
	burstHitmarks = []int{106, 114, 123, 137, 168}
)

const burstDur = 20 * 60

func init() {
	burstFrames = frames.InitAbilSlice(185)
	burstFrames[action.ActionAttack] = 180
	burstFrames[action.ActionSkill] = 172
	burstFrames[action.ActionDash] = 172
	burstFrames[action.ActionJump] = 172
	burstFrames[action.ActionSwap] = 172
}

func (c *char) radiance() bool { return c.StatusIsActive(reactable.PolestarFieldKey) }

func (c *char) Burst(p map[string]int) (action.Info, error) {
	rad := c.radiance()
	tl := c.TalentLvlBurst()
	for i, hm := range burstHitmarks {
		ai := info.AttackInfo{
			ActorIndex: c.Index(),
			Abil:       "Rite to Cleanse the World",
			AttackTag:  attacks.AttackTagElementalBurst,
			ICDTag:     attacks.ICDTagElementalBurst,
			ICDGroup:   attacks.ICDGroupDefault,
			StrikeType: attacks.StrikeTypeBlunt,
			PoiseDMG:   100,
			Element:    attributes.Electro,
			Durability: 25,
			Mult:       burstMid[tl],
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
		c.Core.QueueAttack(ai, ap, hm, hm)
		if rad && ssc > 0 {
			c.Core.QueueAttack(c.sscAI("Rite to Cleanse the World", ssc), ap, hm, hm+2)
		}
	}
	if rad {
		c.QueueCharTask(c.riteBuff, burstHitmarks[0])
	}
	c.SetCD(action.ActionBurst, 18*60)
	c.ConsumeEnergy(5)
	return action.Info{
		Frames:          frames.NewAbilFunc(burstFrames),
		AnimationLength: burstFrames[action.InvalidAction],
		CanQueueAfter:   burstFrames[action.ActionSwap],
		State:           action.BurstState,
	}, nil
}

// riteBuff: for 20s, Royal Guard raises party ATK, Cleaner fills Will and raises Will to Purge DMG (purge()).
func (c *char) riteBuff() {
	c.AddStatus(burstBuffKey, burstDur, false)
	if c.form == formCleaner {
		c.will = willMax
	}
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
				if !c.inGuard() || !c.StatusIsActive(burstBuffKey) {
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
