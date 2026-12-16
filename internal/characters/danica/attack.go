package danica

import (
	"fmt"

	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

const normalHitNum = 4

// ESTIMATES: generic claymore timing (no frame data yet).
var (
	attackFrames   [][]int
	attackHitmarks = [][]int{{26}, {30}, {24, 38}, {46}}
	attackRadius   = []float64{2.2, 2.2, 2.5, 3}
)

func init() {
	attackFrames = make([][]int, normalHitNum)
	next := []int{48, 52, 62, 90}
	for i := range attackFrames {
		last := attackHitmarks[i][len(attackHitmarks[i])-1]
		attackFrames[i] = frames.InitNormalCancelSlice(last, next[i]+10)
		attackFrames[i][action.ActionAttack] = next[i]
		attackFrames[i][action.ActionCharge] = last + 8
	}
}

func (c *char) Attack(p map[string]int) (action.Info, error) {
	n := c.NormalCounter
	anchor := c.anchorActive()
	for j, hm := range attackHitmarks[n] {
		ai := info.AttackInfo{
			ActorIndex:         c.Index(),
			Abil:               fmt.Sprintf("Normal %v", n),
			AttackTag:          attacks.AttackTagNormal,
			ICDTag:             attacks.ICDTagNormalAttack,
			ICDGroup:           attacks.ICDGroupDefault,
			StrikeType:         attacks.StrikeTypeBlunt,
			PoiseDMG:           100,
			Element:            attributes.Physical,
			Durability:         25,
			Mult:               attack[n][c.TalentLvlAttack()],
			HitlagFactor:       0.01,
			HitlagHaltFrames:   0.08 * 60,
			CanBeDefenseHalted: true,
		}
		var cb info.AttackCBFunc
		if anchor {
			ai.Abil = fmt.Sprintf("Storm Anchor Normal %v", n)
			ai.Element = attributes.Electro
			ai.IgnoreInfusion = true
			ai.Mult = anchorNA[n][c.TalentLvlSkill()]
			cb = c.ownWillCB()
		}
		_ = j
		c.QueueCharTask(func() {
			c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.Player(), info.Point{Y: 1}, attackRadius[n]), 0, 0, cb)
		}, hm)
	}
	defer c.AdvanceNormalIndex()
	last := attackHitmarks[n][len(attackHitmarks[n])-1]
	return action.Info{
		Frames: func(next action.Action) int {
			return frames.AtkSpdAdjust(attackFrames[n][next], c.Stat(attributes.AtkSpd))
		},
		AnimationLength: attackFrames[n][action.InvalidAction],
		CanQueueAfter:   last,
		State:           action.NormalAttackState,
	}, nil
}

// ownWillCB: Storm Anchor Normal Attack hits fill Will to Cleanse (once per attack action).
func (c *char) ownWillCB() info.AttackCBFunc {
	done := false
	return func(a info.AttackCB) {
		if done || a.Target.Type() != info.TargettableEnemy {
			return
		}
		done = true
		c.addWill(willOwnHit + 25*float64(c.a4Stacks()))
	}
}
