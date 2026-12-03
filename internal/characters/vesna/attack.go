package vesna

import (
	"fmt"

	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

const normalHitNum = 6

// ESTIMATES (typical 6-hit sword string).
var (
	attackFrames   [][]int
	attackHitmarks = [][]int{{12}, {13}, {10, 20}, {14}, {15}, {20}}
)

func init() {
	attackFrames = make([][]int, normalHitNum)
	next := []int{22, 26, 38, 30, 32, 62}
	toCA := []int{24, 28, 40, 32, 34, 50}
	for i := range attackFrames {
		last := attackHitmarks[i][len(attackHitmarks[i])-1]
		attackFrames[i] = frames.InitNormalCancelSlice(last, next[i]+8)
		attackFrames[i][action.ActionAttack] = next[i]
		attackFrames[i][action.ActionCharge] = toCA[i]
	}
}

func (c *char) Attack(p map[string]int) (action.Info, error) {
	if c.StatusIsActive(c6Key) {
		return c.transpose()
	}
	n := c.NormalCounter
	armed := c.armed()
	np := 1
	if n == 2 || n == 5 {
		np = 2
	}
	pcb := c.pinionCB(np)
	for i, mult := range attack[n] {
		ai := info.AttackInfo{
			ActorIndex: c.Index(),
			Abil:       fmt.Sprintf("Normal %v", n),
			AttackTag:  attacks.AttackTagNormal,
			ICDTag:     attacks.ICDTagNormalAttack,
			ICDGroup:   attacks.ICDGroupDefault,
			StrikeType: attacks.StrikeTypeSlash,
			Element:    attributes.Physical,
			Durability: 25,
			Mult:       mult[c.TalentLvlAttack()],
		}
		if armed {
			ai.Element = attributes.Anemo
			ai.IgnoreInfusion = true
		}
		ap := combat.NewCircleHitOnTarget(c.Core.Combat.Player(), info.Point{Y: 0.6}, 2)
		c.QueueCharTask(func() { c.Core.QueueAttack(ai, ap, 0, 0, pcb) }, attackHitmarks[n][i])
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
