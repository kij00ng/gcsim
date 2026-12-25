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

var (
	bowFrames     [][]int
	bowHitmarks   = [][]int{{17}, {25}, {11, 26}, {15, 24, 35}, {17}}
	spearFrames   [][]int
	spearHitmarks = [][]int{{8}, {6, 20}, {14}, {19, 34, 42}, {41, 50, 59}}
	spearHalt     = []float64{0.02, 0.03, 0.03, 0.03, 0.03}
	// N5 lowers the Seal gauge with its first hit, the others when they start
	spearSealDelay = []int{0, 0, 0, 0, 41}
	spearSeal      = []float64{10, 20, 20, 30, 30}
)

func init() {
	bowFrames = make([][]int, normalHitNum)
	spearFrames = make([][]int, normalHitNum)
	bowNext := []int{35, 26, 39, 44, 52}
	spearNext := []int{14, 28, 23, 38, 80} // footage, first hit to first hit: N1-N2 14f, N3-N4 30f, N4-N5 67f
	for i := 0; i < normalHitNum; i++ {
		bowFrames[i] = frames.InitNormalCancelSlice(bowHitmarks[i][len(bowHitmarks[i])-1], bowNext[i])
		spearFrames[i] = frames.InitNormalCancelSlice(spearHitmarks[i][len(spearHitmarks[i])-1], spearNext[i])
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
			ActorIndex:       c.Index(),
			Abil:             fmt.Sprintf("Blessed Spear %v", n),
			AttackTag:        attacks.AttackTagNormal,
			ICDTag:           attacks.ICDTagAnastasyaHonorNA,
			ICDGroup:         attacks.ICDGroupAnastasyaHonorNA,
			StrikeType:       attacks.StrikeTypePierce,
			Element:          attributes.Cryo,
			Durability:       25,
			IgnoreInfusion:   true,
			HitlagFactor:     0.01,
			HitlagHaltFrames: spearHalt[n] * 60,
			IsDeployable:     n == 4,
			Mult:             spear[n][c.TalentLvlSkill()],
		}
		if j == len(hits)-1 {
			if g, ok := c.glimmer(ai.Abil, spearSSC[n][c.TalentLvlSkill()], spearSSW[n][c.TalentLvlSkill()]); ok {
				g.HitlagFactor, g.HitlagHaltFrames, g.IsDeployable = ai.HitlagFactor, ai.HitlagHaltFrames, ai.IsDeployable
				ai = g
			}
		}
		ai.Mult *= c.c2HonorMult()
		ap := combat.NewCircleHitOnTargetFanAngle(c.Core.Combat.Player(), info.Point{Y: -0.5}, 5, 180)
		c.Core.QueueAttack(ai, ap, hm, hm)
	}
	if d := spearSealDelay[n]; d == 0 {
		c.honorSealHit(spearSeal[n])
	} else {
		c.QueueCharTask(func() { c.honorSealHit(spearSeal[n]) }, d)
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
