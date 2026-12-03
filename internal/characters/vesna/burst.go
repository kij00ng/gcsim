package vesna

import (
	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
)

const (
	burstCD      = 15 * 60
	burstHitmark = 72 // measured: Q press -> Sword Essence gained 72f (YouTube fgOjt-_BLPw)
)

// Measured: Q press -> next Windborne Sword 102f (YouTube fgOjt-_BLPw, 60fps); the HUD is hidden for ~90f
// during the cutscene (YouTube 8p3kbMzzzxU). Dash/jump/swap: estimates just below that.
var burstFrames []int

func init() {
	burstFrames = frames.InitAbilSlice(102)
	burstFrames[action.ActionAttack] = 100
	burstFrames[action.ActionCharge] = 100
	burstFrames[action.ActionSkill] = 100
	burstFrames[action.ActionDash] = 98
	burstFrames[action.ActionJump] = 98
	burstFrames[action.ActionSwap] = 98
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
