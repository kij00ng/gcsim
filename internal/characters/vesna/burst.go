package vesna

import (
	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
)

const (
	burstCD      = 15 * 60
	burstHitmark = 105
)

// ESTIMATES: cutscene of ~1.3s in the rotation guide.
var burstFrames []int

func init() {
	burstFrames = frames.InitAbilSlice(112)
	burstFrames[action.ActionAttack] = 110
	burstFrames[action.ActionSkill] = 110
	burstFrames[action.ActionDash] = 108
	burstFrames[action.ActionJump] = 108
	burstFrames[action.ActionSwap] = 108
}

func (c *char) Burst(p map[string]int) (action.Info, error) {
	tl := c.TalentLvlBurst()
	c.blade("For the Tsaritsa!", burst[tl], burstSSw[tl], attacks.AttackTagElementalBurst, 6.5, burstHitmark)
	c.QueueCharTask(func() {
		c.addDisc(1)
		c.addEssence("burst", essenceBurst)
	}, burstHitmark)

	c.SetCD(action.ActionBurst, burstCD)
	c.ConsumeEnergy(5)

	return action.Info{
		Frames:          frames.NewAbilFunc(burstFrames),
		AnimationLength: burstFrames[action.InvalidAction],
		CanQueueAfter:   burstFrames[action.ActionSwap],
		State:           action.BurstState,
	}, nil
}
