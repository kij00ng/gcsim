package valeriy

import (
	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

// Measured: the leap-and-slam CA lands ~35f after it starts and he is standing ~24f after that; the mortar lands
// ~35f after the cannon stance starts and the stance is held ~60f longer.
const (
	chargeHitmark  = 44 // 2026-11-29: the slam number shows 44f after the CA starts (HUD greys out)
	mortarHitmark  = 35
	directiveStack = 15
	directiveDur   = 18 * 60
	c1EnergyICDKey = "valeriy-c1-icd"
)

var (
	chargeFrames []int
	mortarFrames []int
)

func init() {
	chargeFrames = frames.InitAbilSlice(59)
	chargeFrames[action.ActionAttack] = 57
	chargeFrames[action.ActionSkill] = 50
	chargeFrames[action.ActionBurst] = 50
	chargeFrames[action.ActionDash] = 57 // 2026-11-29: CA -> dash 57f (3 tries, HUD lock)
	chargeFrames[action.ActionJump] = 57
	chargeFrames[action.ActionSwap] = 50

	mortarFrames = frames.InitAbilSlice(95)
	mortarFrames[action.ActionAttack] = 62 // 2026-11-29: N1 press 25-29f after the mortar hit (3 tries)
	mortarFrames[action.ActionSkill] = 70
	mortarFrames[action.ActionBurst] = 70
	mortarFrames[action.ActionDash] = 58 // 2026-11-29: dash 22-24f after the mortar hit (2 of 3 tries)
	mortarFrames[action.ActionJump] = 58
	mortarFrames[action.ActionSwap] = 61 // 2026-11-29 (09-09-46.mp4): swap 26f after the mortar hit (3 tries)
}

func (c *char) ChargeAttack(p map[string]int) (action.Info, error) {
	if c.momentum >= mortarThreshold {
		return c.mortar()
	}
	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       "Charge Attack",
		AttackTag:  attacks.AttackTagExtra,
		ICDTag:     attacks.ICDTagExtraAttack,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeBlunt,
		Element:    attributes.Physical,
		Durability: 25,
		Mult:       charge[c.TalentLvlAttack()],
	}
	c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.Player(), info.Point{Y: 1.5}, 3), chargeHitmark, chargeHitmark)
	return action.Info{
		Frames:          frames.NewAbilFunc(chargeFrames),
		AnimationLength: chargeFrames[action.InvalidAction],
		CanQueueAfter:   chargeHitmark,
		State:           action.ChargeAttackState,
	}, nil
}

// mortar: Direct-Fire Mortar: Point-Blank Bombardment. Consumes all Impact Momentum and grants 15 stacks of
// Offensive Directive for 18s.
func (c *char) mortar() (action.Info, error) {
	used := c.momentum
	c.momentum = 0
	mult := mortar[c.TalentLvlAttack()]
	if c.Base.Cons >= 6 {
		mult *= 2
	}
	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       "Direct-Fire Mortar: Point-Blank Bombardment",
		AttackTag:  attacks.AttackTagExtra,
		ICDTag:     attacks.ICDTagExtraAttack,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeBlunt,
		Element:    attributes.Electro,
		Durability: 50,
		Mult:       mult,
	}
	c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.PrimaryTarget(), nil, 4), mortarHitmark, mortarHitmark, c.c6CB)
	c.QueueCharTask(func() {
		c.directive = directiveStack
		c.directiveEnd = c.Core.F + directiveDur
		c.directiveUsed = used
		c.Core.Log.NewEvent("valeriy offensive directive", glog.LogCharacterEvent, c.Index()).
			Write("stacks", c.directive).
			Write("momentum_used", used)
		c.c1OnMortar(used)
	}, mortarHitmark+1) // after the mortar's own hit, so it does not consume a stack

	return action.Info{
		Frames:          frames.NewAbilFunc(mortarFrames),
		AnimationLength: mortarFrames[action.InvalidAction],
		CanQueueAfter:   mortarHitmark,
		State:           action.ChargeAttackState,
	}, nil
}
