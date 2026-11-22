package lohen

import (
	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

// ESTIMATES from xxAT6ZHhd-U: in Masterstroke the N1C loop is ~46.5f; the CA hits land 27f and
// 33f after the CA starts (6f apart) and the next N1/E can be pressed at the 1st CA hit.
var (
	chargeFrames   []int
	chargeHitmarks = []int{27, 33}
)

func init() {
	chargeFrames = frames.InitAbilSlice(50)
	chargeFrames[action.ActionAttack] = 27
	chargeFrames[action.ActionSkill] = 30
	chargeFrames[action.ActionBurst] = 30
	chargeFrames[action.ActionDash] = 27
	chargeFrames[action.ActionJump] = 28
	chargeFrames[action.ActionSwap] = 33
}

func (c *char) ChargeAttack(p map[string]int) (action.Info, error) {
	enhanced := c.inMasterstroke()
	for i, hm := range chargeHitmarks {
		ai := info.AttackInfo{
			ActorIndex: c.Index(),
			Abil:       "Charge",
			AttackTag:  attacks.AttackTagExtra,
			ICDTag:     attacks.ICDTagExtraAttack,
			ICDGroup:   attacks.ICDGroupDefault,
			StrikeType: attacks.StrikeTypeSpear,
			Element:    attributes.Physical,
			Durability: 25,
			Mult:       charge[c.TalentLvlAttack()],
		}
		var cbs []info.AttackCBFunc
		if enhanced {
			ai.Abil = "Masterstroke Charge"
			ai.Element = attributes.Cryo
			ai.IgnoreInfusion = true
			ai.Mult = skillCharge[c.skillLvl()]
			cbs = append(cbs, c.joyCB(), c.c2CB())
		}
		if i == 1 {
			ai.Abil += " (2)"
		}
		ap := combat.NewCircleHitOnTarget(c.Core.Combat.Player(), info.Point{Y: 1}, 3)
		c.QueueCharTask(func() {
			c.Core.QueueAttack(ai, ap, 0, 0, cbs...)
		}, hm)
	}

	return action.Info{
		Frames:          frames.NewAbilFunc(chargeFrames),
		AnimationLength: chargeFrames[action.InvalidAction],
		CanQueueAfter:   chargeHitmarks[0],
		State:           action.ChargeAttackState,
	}, nil
}
