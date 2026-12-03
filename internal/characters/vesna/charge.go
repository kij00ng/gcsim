package vesna

import (
	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

// Measured (YouTube fgOjt-_BLPw, 60fps, 7 Charged Attacks): press -> next Charged Attack 58-74f (median ~64),
// damage number ~28f after the press. Charged -> skill is gated by the pinions' essence (~53f), so the skill
// cancel itself is not visible; 36 is an estimate below that. Dash/jump/swap: estimates.
var (
	chargeFrames  []int
	chargeHitmark = 28
)

func init() {
	chargeFrames = frames.InitAbilSlice(66)
	chargeFrames[action.ActionAttack] = 64
	chargeFrames[action.ActionCharge] = 64
	chargeFrames[action.ActionSkill] = 36
	chargeFrames[action.ActionBurst] = 36
	chargeFrames[action.ActionDash] = 32
	chargeFrames[action.ActionJump] = 32
	chargeFrames[action.ActionSwap] = 40
}

func (c *char) ChargeAttack(p map[string]int) (action.Info, error) {
	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       "Charge",
		AttackTag:  attacks.AttackTagExtra,
		ICDTag:     attacks.ICDTagExtraAttack,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeBlunt,
		Element:    attributes.Physical,
		Durability: 25,
		Mult:       charge[c.TalentLvlAttack()],
	}
	if c.armed() {
		ai.Element = attributes.Anemo
		ai.IgnoreInfusion = true
	}
	pcb := c.pinionCB(2)
	ap := combat.NewCircleHitOnTarget(c.Core.Combat.Player(), info.Point{Y: 1}, 3)
	c.QueueCharTask(func() { c.Core.QueueAttack(ai, ap, 0, 0, pcb) }, chargeHitmark)

	return action.Info{
		Frames:          frames.NewAbilFunc(chargeFrames),
		AnimationLength: chargeFrames[action.InvalidAction],
		CanQueueAfter:   chargeHitmark,
		State:           action.ChargeAttackState,
	}, nil
}
