package lohen

import (
	"fmt"

	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

const normalHitNum = 5

// ESTIMATES. N1 hitmark (19f) and N1 -> CA (20f) were measured in Masterstroke from xxAT6ZHhd-U
// (button-hold start to the 1st damage number). N2-N5 use the ~44-48f hit spacing seen in a
// showcase video (eEVgPw9NlEs); the same animations are assumed for both states.
var (
	attackFrames   [][]int
	attackHitmarks = [][]int{{19}, {20}, {12, 20, 28}, {20}, {20, 38}}
	attackRadius   = []float64{2.4, 2.4, 2.6, 2.8, 3.2}
)

func init() {
	attackFrames = make([][]int, normalHitNum)
	next := []int{47, 47, 44, 48, 60}
	toCA := []int{20, 24, 32, 24, 42}
	for i := range attackFrames {
		last := attackHitmarks[i][len(attackHitmarks[i])-1]
		attackFrames[i] = frames.InitNormalCancelSlice(last, next[i]+5)
		attackFrames[i][action.ActionAttack] = next[i]
		attackFrames[i][action.ActionCharge] = toCA[i]
	}
}

func (c *char) Attack(p map[string]int) (action.Info, error) {
	enhanced := c.inMasterstroke()
	n := c.NormalCounter

	for i := range attackHitmarks[n] {
		ai := info.AttackInfo{
			ActorIndex: c.Index(),
			Abil:       fmt.Sprintf("Normal %v", n),
			AttackTag:  attacks.AttackTagNormal,
			ICDTag:     attacks.ICDTagNormalAttack,
			ICDGroup:   attacks.ICDGroupDefault,
			StrikeType: attacks.StrikeTypeSpear,
			Element:    attributes.Physical,
			Durability: 25,
			Mult:       attack[n][i][c.TalentLvlAttack()],
		}
		var cbs []info.AttackCBFunc
		if enhanced {
			ai.Abil = fmt.Sprintf("Masterstroke Normal %v", n)
			ai.Element = attributes.Cryo
			ai.IgnoreInfusion = true
			ai.Mult = skillAttack[n][i][c.skillLvl()]
			cbs = append(cbs, c.joyCB(), c.c2CB())
		}
		ap := combat.NewCircleHitOnTarget(c.Core.Combat.Player(), info.Point{Y: 0.5}, attackRadius[n])
		c.QueueCharTask(func() {
			c.Core.QueueAttack(ai, ap, 0, 0, cbs...)
		}, attackHitmarks[n][i])
	}

	defer c.AdvanceNormalIndex()

	return action.Info{
		Frames: func(next action.Action) int {
			return frames.AtkSpdAdjust(attackFrames[n][next], c.Stat(attributes.AtkSpd))
		},
		AnimationLength: attackFrames[n][action.InvalidAction],
		CanQueueAfter:   attackHitmarks[n][len(attackHitmarks[n])-1],
		State:           action.NormalAttackState,
	}, nil
}

// joyCB adds Joy once per attack (the datamine adds it on hitting an enemy).
func (c *char) joyCB() info.AttackCBFunc {
	done := false
	return func(a info.AttackCB) {
		if done || a.Target.Type() != info.TargettableEnemy {
			return
		}
		done = true
		c.addJoy(joyPerHit)
	}
}
