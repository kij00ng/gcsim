package anastasya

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

// ESTIMATES (no frame data yet): bow string and the Blessed Spear string.
var (
	bowFrames     [][]int
	bowHitmarks   = [][]int{{16}, {17}, {16, 26}, {18, 24, 30}, {34}}
	spearFrames   [][]int
	spearHitmarks = [][]int{{18}, {14, 26}, {28}, {12, 22, 32}, {14, 26, 40}}
	spearRadius   = []float64{2.5, 2.5, 3, 3, 3.5}
)

func init() {
	bowFrames = make([][]int, normalHitNum)
	spearFrames = make([][]int, normalHitNum)
	bowNext := []int{24, 26, 38, 44, 62}
	spearNext := []int{30, 40, 40, 48, 70}
	for i := 0; i < normalHitNum; i++ {
		b := bowHitmarks[i][len(bowHitmarks[i])-1]
		bowFrames[i] = frames.InitNormalCancelSlice(b, bowNext[i]+8)
		bowFrames[i][action.ActionAttack] = bowNext[i]
		s := spearHitmarks[i][len(spearHitmarks[i])-1]
		spearFrames[i] = frames.InitNormalCancelSlice(s, spearNext[i]+8)
		spearFrames[i][action.ActionAttack] = spearNext[i]
	}
}

func (c *char) Attack(p map[string]int) (action.Info, error) {
	if c.honor() {
		return c.spearAttack(), nil
	}
	n := c.NormalCounter
	travel, ok := p["travel"]
	if !ok {
		travel = 10
	}
	for _, hm := range bowHitmarks[n] {
		ai := info.AttackInfo{
			ActorIndex: c.Index(),
			Abil:       fmt.Sprintf("Normal %v", n),
			AttackTag:  attacks.AttackTagNormal,
			ICDTag:     attacks.ICDTagNormalAttack,
			ICDGroup:   attacks.ICDGroupDefault,
			StrikeType: attacks.StrikeTypePierce,
			Element:    attributes.Physical,
			Durability: 25,
			Mult:       attack[n][c.TalentLvlAttack()],
		}
		c.Core.QueueAttack(ai, combat.NewBoxHit(c.Core.Combat.Player(), c.Core.Combat.PrimaryTarget(), info.Point{Y: -0.5}, 0.1, 1), hm, hm+travel)
	}
	defer c.AdvanceNormalIndex()
	last := bowHitmarks[n][len(bowHitmarks[n])-1]
	return action.Info{
		Frames: func(next action.Action) int {
			return frames.AtkSpdAdjust(bowFrames[n][next], c.Stat(attributes.AtkSpd))
		},
		AnimationLength: bowFrames[n][action.InvalidAction],
		CanQueueAfter:   last,
		State:           action.NormalAttackState,
	}, nil
}

// spearAttack: Blessed Spear: Dolgomernoye. Cryo (cannot be overridden). In Radiance the final instance of each
// attack becomes Stellar Glimmer DMG.
func (c *char) spearAttack() action.Info {
	n := c.NormalCounter
	hits := spearHitmarks[n]
	for j, hm := range hits {
		ai := info.AttackInfo{
			ActorIndex:     c.Index(),
			Abil:           fmt.Sprintf("Blessed Spear %v", n),
			AttackTag:      attacks.AttackTagNormal,
			ICDTag:         attacks.ICDTagNormalAttack,
			ICDGroup:       attacks.ICDGroupDefault,
			StrikeType:     attacks.StrikeTypeSlash,
			Element:        attributes.Cryo,
			Durability:     25,
			IgnoreInfusion: true,
			Mult:           spear[n][c.TalentLvlSkill()],
		}
		if j == len(hits)-1 {
			if g, ok := c.glimmer(ai.Abil, spearSSC[n][c.TalentLvlSkill()], spearSSW[n][c.TalentLvlSkill()]); ok {
				ai = g
			}
		}
		ai.Mult *= c.c2HonorMult()
		ap := combat.NewCircleHitOnTarget(c.Core.Combat.PrimaryTarget(), nil, spearRadius[n])
		c.Core.QueueAttack(ai, ap, hm, hm)
	}
	defer c.AdvanceNormalIndex()
	last := hits[len(hits)-1]
	return action.Info{
		Frames: func(next action.Action) int {
			return frames.AtkSpdAdjust(spearFrames[n][next], c.Stat(attributes.AtkSpd))
		},
		AnimationLength: spearFrames[n][action.InvalidAction],
		CanQueueAfter:   last,
		State:           action.NormalAttackState,
	}
}
