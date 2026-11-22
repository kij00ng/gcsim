package lohen

import (
	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

const (
	burstCD        = 15 * 60
	burstExtend    = 99 // 1.65s Masterstroke extension
	burstFirstHit  = 108
	burstHitGap    = 13
	burstHits      = 6
	burstRadius    = 6.5
	burstEnergyDel = 5
)

// ESTIMATES from xxAT6ZHhd-U: the cast has a ~96f cutscene, the 1st hit lands ~108f after the
// press and the next N1 can start ~120f after the press. The 6 slashes are spaced ~13f apart.
var burstFrames []int

func init() {
	burstFrames = frames.InitAbilSlice(125)
	burstFrames[action.ActionAttack] = 120
	burstFrames[action.ActionCharge] = 120
	burstFrames[action.ActionSkill] = 120
	burstFrames[action.ActionDash] = 118
	burstFrames[action.ActionJump] = 118
	burstFrames[action.ActionSwap] = 118
}

func (c *char) Burst(p map[string]int) (action.Info, error) {
	inMS := c.inMasterstroke()
	if inMS {
		c.ExtendStatus(masterKey, burstExtend)
		if c.Base.Cons >= 4 {
			c.will = c.willMax()
		}
	}
	willUsed := c.will
	if !(inMS && c.Base.Cons >= 6) {
		c.will = 0
	}
	if inMS {
		c.hexereiOnSpend(willUsed)
		c.c2OnSpend()
		c.c6OnSpend(false)
	}
	c.c4OnBurst()

	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       "Manifest Judgment",
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagElementalBurst,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeSlash,
		Element:    attributes.Cryo,
		Durability: 25,
		Mult:       burst[c.TalentLvlBurst()] * willBonus(willUsed, burstWill),
	}
	c6 := inMS && c.Base.Cons >= 6
	for i := 0; i < burstHits; i++ {
		c.Core.Tasks.Add(func() {
			snap := c.Snapshot(&ai)
			if c6 {
				snap.Stats[attributes.CD] += 1.75
			}
			c.Core.QueueAttackWithSnap(ai, snap,
				combat.NewCircleHitOnTarget(c.Core.Combat.Player(), info.Point{Y: 2}, burstRadius), 0)
		}, burstFirstHit+i*burstHitGap)
	}

	c.SetCD(action.ActionBurst, burstCD)
	c.ConsumeEnergy(burstEnergyDel)

	return action.Info{
		Frames:          frames.NewAbilFunc(burstFrames),
		AnimationLength: burstFrames[action.InvalidAction],
		CanQueueAfter:   burstFrames[action.ActionSwap],
		State:           action.BurstState,
	}, nil
}
