package danica

import (
	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

// ESTIMATES: 2 spinning hits then the final slash (claymore spin, no frame data yet).
var (
	chargeFrames   []int
	chargeHitmarks = []int{30, 60, 95}
)

func init() {
	chargeFrames = frames.InitAbilSlice(130)
	chargeFrames[action.ActionAttack] = 125
	chargeFrames[action.ActionSkill] = 100
	chargeFrames[action.ActionBurst] = 100
	chargeFrames[action.ActionDash] = 100
	chargeFrames[action.ActionJump] = 100
	chargeFrames[action.ActionSwap] = 100
}

func (c *char) ChargeAttack(p map[string]int) (action.Info, error) {
	for i, hm := range chargeHitmarks {
		ai := info.AttackInfo{
			ActorIndex: c.Index(),
			Abil:       "Charged Attack Cyclic",
			AttackTag:  attacks.AttackTagExtra,
			ICDTag:     attacks.ICDTagExtraAttack,
			ICDGroup:   attacks.ICDGroupDefault,
			StrikeType: attacks.StrikeTypeBlunt,
			PoiseDMG:   60,
			Element:    attributes.Physical,
			Durability: 25,
			Mult:       chargeCyclic[c.TalentLvlAttack()],
		}
		if i == len(chargeHitmarks)-1 {
			ai.Abil = "Charged Attack Final"
			ai.Mult = chargeFinal[c.TalentLvlAttack()]
			ai.PoiseDMG = 120
		}
		c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 3), hm, hm)
	}
	return action.Info{
		Frames:          frames.NewAbilFunc(chargeFrames),
		AnimationLength: chargeFrames[action.InvalidAction],
		CanQueueAfter:   chargeHitmarks[len(chargeHitmarks)-1],
		State:           action.ChargeAttackState,
	}, nil
}

// ActionStam: 40 Stamina per second of spinning, ~1.6s here.
func (c *char) ActionStam(a action.Action, p map[string]int) float64 {
	if a == action.ActionCharge {
		return 64
	}
	return c.Character.ActionStam(a, p)
}
