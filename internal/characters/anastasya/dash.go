package anastasya

import (
	"github.com/genshinsim/gcsim/pkg/core/action"
)

const (
	honorDashLength   = 14
	honorDashToAttack = 15
)

// Dash: with the Blessing of Honor the dash is a short blink.
func (c *char) Dash(p map[string]int) (action.Info, error) {
	if !c.honor() {
		return c.Character.Dash(p)
	}
	c.ApplyDashCD()
	c.Core.Tasks.Add(func() {
		req := c.Core.Player.AbilStamCost(c.Index(), action.ActionDash, p)
		c.Core.Player.UseStam(req, action.ActionDash)
	}, honorDashLength)
	jump := c.DashToJumpLength()
	return action.Info{
		Frames: func(next action.Action) int {
			switch next {
			case action.ActionJump:
				return jump
			case action.ActionAttack:
				return honorDashToAttack
			default:
				return honorDashLength
			}
		},
		AnimationLength: honorDashToAttack,
		CanQueueAfter:   min(jump, honorDashLength),
		State:           action.DashState,
	}, nil
}
