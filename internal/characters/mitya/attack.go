package mitya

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

// Measured (user recording): N1 lands 23f after the press (projectile travel included); while mashing the
// hits are 30f / 47f / 31f apart. The same 23f hitmark is assumed for N2/N3.
var (
	attackFrames   [][]int
	attackHitmarks = []int{23, 23, 23}
)

func init() {
	attackFrames = make([][]int, normalHitNum)
	next := []int{30, 47, 31}
	toCA := []int{28, 40, 31}
	for i := range attackFrames {
		attackFrames[i] = frames.InitNormalCancelSlice(attackHitmarks[i], next[i]+8)
		attackFrames[i][action.ActionAttack] = next[i]
		attackFrames[i][action.ActionCharge] = toCA[i]
	}
	// Measured 2026-11-29 (3 tries each): N1 -> dash 22-26f, N1 -> swap 23-29f after the press.
	attackFrames[0][action.ActionDash] = 24
	attackFrames[0][action.ActionJump] = 24
	attackFrames[0][action.ActionSwap] = 26
}

func (c *char) Attack(p map[string]int) (action.Info, error) {
	n := c.NormalCounter
	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       fmt.Sprintf("Normal %v", n),
		AttackTag:  attacks.AttackTagNormal,
		ICDTag:     attacks.ICDTagNormalAttack,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Electro,
		Durability: 25,
		Mult:       attack[n][c.TalentLvlAttack()],
	}
	c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.PrimaryTarget(), nil, 1), attackHitmarks[n], attackHitmarks[n])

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
