package valeriy

import (
	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

// Measured (user recording 2026-11-29, 3 tries): no cutscene; the shield rises right after the press, the slam
// lands ~55f after the press and he is standing again ~90f after it. Thunderburst Shells start ~78f after the slam
// and fall at slightly irregular times: 11-13 shells (avg ~12) spread over ~12.5s, i.e. ~66f apart on average.
const (
	burstCD       = 15 * 60
	burstHitmark  = 55
	shellStart    = burstHitmark + 78
	shellInterval = 66
	shellCount    = 12
	shellDur      = shellCount * shellInterval
)

var burstFrames []int

func init() {
	burstFrames = frames.InitAbilSlice(90)
	burstFrames[action.ActionAttack] = 88
	burstFrames[action.ActionCharge] = 88
	burstFrames[action.ActionSkill] = 88
	// 2026-11-29 (3 tries each): Q -> swap 61-64f, Q -> dash ~66f after the press.
	burstFrames[action.ActionDash] = 66
	burstFrames[action.ActionJump] = 66
	burstFrames[action.ActionSwap] = 62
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
