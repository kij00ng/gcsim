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

// Measured hit to hit, from the flash of the enemy in C0 recordings (attack speed +0%): N1-N2 37f, N2-N3a 47f,
// N3a-N3b 18f, N3b-N4 56f (44-46f at +40%), N4-N1 61f. N4-N4 is 57-60f at +60% in the damage log of a release video.
// Those gaps include hitlag (about 5f per hit, from N4 hit to Will to Purge hit 45-52f with a 44f hitmark).
// ESTIMATE: N4 into N2 or N3 (one or two Will to Purge used) is kept at the N4-N4 value.
// The special skill, Burst, dash and swap cancel right after the hit; N3 can be cancelled after its first hit.
var (
	attackFrames   [][]int
	attackHitmarks = [][]int{{24}, {26}, {35, 48}, {34}}
	attackRadius   = []float64{2.2, 2.2, 2.5, 3}
)

// n4ToN1: N4 recovers faster into N1 than into another N4.
const n4ToN1 = 66

func init() {
	attackFrames = make([][]int, normalHitNum)
	next := []int{30, 33, 65, 82}
	for i := range attackFrames {
		attackFrames[i] = frames.InitNormalCancelSlice(attackHitmarks[i][0]+1, next[i]+10)
		attackFrames[i][action.ActionAttack] = next[i]
		attackFrames[i][action.ActionCharge] = next[i]
		attackFrames[i][action.ActionWalk] = next[i] + 10
	}
}

func (c *char) Attack(p map[string]int) (action.Info, error) {
	anchor := c.anchorActive()
	c.NormalCounter = c.nextHit()
	n := c.NormalCounter
	spd := c.Stat(attributes.AtkSpd)
	started := c.Core.F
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
			HitlagHaltFrames:   0.02 * 60,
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
		c.QueueCharTask(func() {
			// N3's second hit is lost when the first one is cancelled
			if j > 0 && (c.Core.Player.Active() != c.Index() || c.Core.Player.CurrentState() != action.NormalAttackState || c.Core.Player.CurrentStateStart() != started) {
				return
			}
			c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.Player(), info.Point{Y: 1}, attackRadius[n]), 0, 0, cb)
		}, frames.AtkSpdAdjust(hm, spd))
	}
	defer c.AdvanceNormalIndex()
	return action.Info{
		Frames: func(next action.Action) int {
			f := attackFrames[n][next]
			if n == normalHitNum-1 && next == action.ActionAttack && c.nextHit() == 0 {
				f = n4ToN1
			}
			return frames.AtkSpdAdjust(f, spd)
		},
		AnimationLength: attackFrames[n][action.InvalidAction],
		CanQueueAfter:   frames.AtkSpdAdjust(attackHitmarks[n][0]+1, spd),
		State:           action.NormalAttackState,
	}, nil
}

// skippedHits: each Will to Purge removes one more hit from the front of the string (max 3, only N4 is left).
func (c *char) skippedHits() int {
	if c.form != formCleaner {
		return 0
	}
	return min(c.purges, normalHitNum-1)
}

// nextHit is the step (0-3) of the string the next Normal Attack uses.
func (c *char) nextHit() int {
	if !c.anchorActive() {
		return c.NormalCounter
	}
	return max(c.NormalCounter, c.skippedHits())
}

// ownWillCB: Storm Anchor Normal Attack hits fill Will to Cleanse (once per attack action), but not as a Royal Guard.
func (c *char) ownWillCB() info.AttackCBFunc {
	done := false
	return func(a info.AttackCB) {
		if done || a.Target.Type() != info.TargettableEnemy || c.form == formGuard {
			return
		}
		done = true
		c.addWill(willOwnHit + 25*float64(c.a4Stacks()))
	}
}
