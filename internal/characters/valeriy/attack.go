package valeriy

import (
	"fmt"

	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

const normalHitNum = 3

// Measured (user recording): N1 lands 20-21f after the press; while mashing the hits are 19f / 48f / 28f apart,
// and a CA after N1 lands 45f after the N1 hit. N2/N3 hitmarks are ESTIMATES chosen to keep those spacings.
var (
	attackFrames   [][]int
	attackHitmarks = []int{21, 17, 25}
)

func init() {
	attackFrames = make([][]int, normalHitNum)
	next := []int{23, 40, 32}
	toCA := []int{21, 30, 35} // N1 -> CA: the HUD greys out 21f after the N1 press (3 tries, 2026-11-29)
	for i := range attackFrames {
		attackFrames[i] = frames.InitNormalCancelSlice(attackHitmarks[i], next[i]+8)
		attackFrames[i][action.ActionAttack] = next[i]
		attackFrames[i][action.ActionCharge] = toCA[i]
	}
	attackFrames[0][action.ActionSwap] = 24 // measured 2026-11-29: N1 -> swap 23-26f (3 tries)
	attackFrames[0][action.ActionDash] = 33 // 2026-11-29: N1 -> dash 31f, 35f (2 tries)
	attackFrames[0][action.ActionJump] = 33
	attackFrames[0][action.InvalidAction] = max(attackFrames[0][action.InvalidAction], 33)
}

func (c *char) Attack(p map[string]int) (action.Info, error) {
	n := c.NormalCounter
	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       fmt.Sprintf("Normal %v", n),
		AttackTag:  attacks.AttackTagNormal,
		ICDTag:     attacks.ICDTagNormalAttack,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeSlash,
		Element:    attributes.Physical,
		Durability: 25,
		Mult:       attack[n][c.TalentLvlAttack()],
	}
	ap := combat.NewCircleHitOnTarget(c.Core.Combat.Player(), info.Point{Y: 0.6}, 2)
	c.QueueCharTask(func() { c.Core.QueueAttack(ai, ap, 0, 0) }, attackHitmarks[n])

	defer c.AdvanceNormalIndex()
	return action.Info{
		Frames: func(next action.Action) int {
			return frames.AtkSpdAdjust(attackFrames[n][next], c.Stat(attributes.AtkSpd))
		},
		AnimationLength: attackFrames[n][action.InvalidAction],
		CanQueueAfter:   attackHitmarks[n],
		State:           action.NormalAttackState,
	}, nil
}
