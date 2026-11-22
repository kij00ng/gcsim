package vesna

import (
	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

// ESTIMATES: single stomp.
var (
	chargeFrames  []int
	chargeHitmark = 20
)

func init() {
	chargeFrames = frames.InitAbilSlice(45)
	chargeFrames[action.ActionAttack] = 40
	chargeFrames[action.ActionCharge] = 40
	chargeFrames[action.ActionSkill] = 34
	chargeFrames[action.ActionBurst] = 34
	chargeFrames[action.ActionDash] = 24
	chargeFrames[action.ActionJump] = 24
	chargeFrames[action.ActionSwap] = 34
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
	pcb := c.pinionCB()
	ap := combat.NewCircleHitOnTarget(c.Core.Combat.Player(), info.Point{Y: 1}, 3)
	c.QueueCharTask(func() { c.Core.QueueAttack(ai, ap, 0, 0, pcb) }, chargeHitmark)

	return action.Info{
		Frames:          frames.NewAbilFunc(chargeFrames),
		AnimationLength: chargeFrames[action.InvalidAction],
		CanQueueAfter:   chargeHitmark,
		State:           action.ChargeAttackState,
	}, nil
}
