package valeriy

import (
	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

// Measured: no cutscene; the shield slam flashes ~12f after the press, the shell is fired upward ~40f and he is
// standing again ~70-78f after the press. Shell count/interval: ESTIMATE of one volley per second for 12s.
const (
	burstCD       = 15 * 60
	burstHitmark  = 15
	shellStart    = 90
	shellInterval = 60
	shellCount    = 12
	shellDur      = 12 * 60
)

var burstFrames []int

func init() {
	burstFrames = frames.InitAbilSlice(76)
	burstFrames[action.ActionAttack] = 72
	burstFrames[action.ActionCharge] = 72
	burstFrames[action.ActionSkill] = 72
	burstFrames[action.ActionDash] = 70
	burstFrames[action.ActionJump] = 70
	burstFrames[action.ActionSwap] = 70
}

func (c *char) Burst(p map[string]int) (action.Info, error) {
	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       "Focused Fire: Lightning Salvo",
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagElementalBurst,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeBlunt,
		Element:    attributes.Electro,
		Durability: 25,
		Mult:       burst[c.TalentLvlBurst()],
	}
	c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 6), burstHitmark, burstHitmark)

	c.shellUntil = c.Core.F + shellStart + shellDur
	c.a1Gained = 0
	shellMult := shell[c.TalentLvlBurst()]
	if c.Base.Cons >= 6 {
		shellMult *= 2
	}
	for i := 0; i < shellCount; i++ {
		c.Core.Tasks.Add(func() {
			sai := ai
			sai.Abil = "Thunderburst Shell"
			sai.ICDTag = attacks.ICDTagElementalBurst
			sai.Mult = shellMult
			c.Core.QueueAttack(sai, combat.NewCircleHitOnTarget(c.Core.Combat.PrimaryTarget(), nil, 3), 0, 0, c.c6CB)
		}, shellStart+i*shellInterval)
	}

	c.SetCD(action.ActionBurst, burstCD)
	c.ConsumeEnergy(5)
	return action.Info{
		Frames:          frames.NewAbilFunc(burstFrames),
		AnimationLength: burstFrames[action.InvalidAction],
		CanQueueAfter:   burstFrames[action.ActionSwap],
		State:           action.BurstState,
	}, nil
}
