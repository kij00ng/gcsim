package mitya

import (
	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

const (
	burstCD      = 15 * 60
	burstHitmark = 121 // measured: ~1.6s cutscene, the wave lands ~2s after the press
	burstBeacons = 3
)

var burstFrames []int

func init() {
	burstFrames = frames.InitAbilSlice(130)
	burstFrames[action.ActionAttack] = 124
	burstFrames[action.ActionCharge] = 124
	burstFrames[action.ActionSkill] = 124
	// Measured 2026-11-29 (3 tries each, from the cutscene start): Q -> dash 112-115f, Q -> swap 112-115f.
	burstFrames[action.ActionDash] = 113
	burstFrames[action.ActionJump] = 113
	burstFrames[action.ActionSwap] = 114
}

func (c *char) Burst(p map[string]int) (action.Info, error) {
	c.QueueCharTask(func() {
		ai := info.AttackInfo{
			ActorIndex: c.Index(),
			Abil:       "Analysis: Gradient Theory",
			AttackTag:  attacks.AttackTagElementalBurst,
			ICDTag:     attacks.ICDTagElementalBurst,
			ICDGroup:   attacks.ICDGroupDefault,
			StrikeType: attacks.StrikeTypeDefault,
			Element:    attributes.Electro,
			Durability: 50,
			Mult:       burstAtk[c.TalentLvlBurst()],
			FlatDmg:    burstEM[c.TalentLvlBurst()] * c.Stat(attributes.EM),
		}
		c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 8), 0, 0)
		for i := 0; i < burstBeacons; i++ {
			c.addBeacon("burst")
		}
	}, burstHitmark)

	c.SetCD(action.ActionBurst, burstCD)
	c.ConsumeEnergy(5)
	return action.Info{
		Frames:          frames.NewAbilFunc(burstFrames),
		AnimationLength: burstFrames[action.InvalidAction],
		CanQueueAfter:   burstFrames[action.ActionDash],
		State:           action.BurstState,
	}, nil
}
