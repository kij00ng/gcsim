package anastasya

import (
	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	loveStart    = 100 // To the New World is active before the earliest swap
	loveHitmark  = 105
	honorSealF   = 100
	honorHitmark = 109 // footage: 8 to 9 frames before the next Normal Attack lands (KQM: 116)
	loveDur      = 20 * 60
	honorSealDur = 14 * 60
	burstCD      = 18 * 60
)

var (
	loveFrames       []int
	honorBurstFrames []int
)

func init() {
	loveFrames = frames.InitAbilSlice(109)
	loveFrames[action.ActionSwap] = 103 // footage: the next character is on field when the cutscene ends (101 to 104)
	honorBurstFrames = frames.InitAbilSlice(108)
	honorBurstFrames[action.ActionSwap] = 106
}

func (c *char) ActionReady(a action.Action, p map[string]int) (bool, action.Failure) {
	if c.triumphF == c.Core.F {
		return false, action.SwapCD // the Triumph animation starts next frame (see entranceTriumph)
	}
	if a == action.ActionSkill && p["hold"] == 0 && c.honor() {
		return true, action.NoFailure // a Doom, the C6 hit or the end of the Blessing: none of them needs the cooldown
	}
	return c.Character.ActionReady(a, p)
}

func (c *char) Burst(p map[string]int) (action.Info, error) {
	c.SetCD(action.ActionBurst, burstCD)
	c.ConsumeEnergy(7)
	if c.honor() {
		return c.burstHonor(), nil
	}
	return c.burstLove(), nil
}

func (c *char) burstLove() action.Info {
	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       "To the New World",
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagElementalBurst,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Cryo,
		Durability: 25,
		Mult:       burstLove[c.TalentLvlBurst()],
	}
	c.Core.QueueAttack(ai, c.burstArea(), loveHitmark, loveHitmark)
	if c.StatusIsActive(crownKey) {
		c.ExtendStatus(crownKey, loveStart+loveDur) // pauses the Crown timer
	}
	c.AddStatus(loveBurstKey, loveStart+loveDur, false)
	c.QueueCharTask(func() {
		c.loveToSeal = true
		c.triumphEnd = c.Core.F + triumphDur
		c.glimmerBuff(burstGlimmer[c.TalentLvlBurst()])
	}, loveStart)
	return action.Info{
		Frames:          frames.NewAbilFunc(loveFrames),
		AnimationLength: loveFrames[action.InvalidAction],
		CanQueueAfter:   loveFrames[action.ActionSwap],
		State:           action.BurstState,
	}
}

func (c *char) burstHonor() action.Info {
	c.QueueCharTask(func() {
		c.ExtendStatus(honorKey, honorSealDur) // pauses the Blessing timer
		c.AddStatus(honorBurstKey, honorSealDur, false)
		c.sealOthers()
	}, honorSealF)
	c.QueueCharTask(func() {
		tl := c.TalentLvlBurst()
		c2 := c.c2HonorMult()
		ai := c.sscOrGlimmer("The Evernight Yields to Dawn", burstHonorSSC[tl]*c2, burstHonorSSW[tl]*c2)
		c.Core.QueueAttack(ai, c.burstArea(), 0, 0)
	}, honorHitmark)
	return action.Info{
		Frames:          frames.NewAbilFunc(honorBurstFrames),
		AnimationLength: honorBurstFrames[action.InvalidAction],
		CanQueueAfter:   honorBurstFrames[action.ActionSwap],
		State:           action.BurstState,
	}
}

func (c *char) burstArea() info.AttackPattern {
	return combat.NewBoxHitOnTarget(c.Core.Combat.Player(), info.Point{Y: -5}, 14, 12)
}

// glimmerBuff: To the New World: party Stellar Glimmer reaction DMG +x for 20s.
func (c *char) glimmerBuff(v float64) {
	for _, x := range c.Core.Player.Chars() {
		x.AddReactBonusMod(character.ReactBonusMod{
			Base: modifier.NewBase("anastasya-new-world-dmg", loveDur),
			Amount: func(ai info.AttackInfo) float64 {
				if !ai.AttackTag.IsStellar() {
					return 0
				}
				return v
			},
		})
	}
}
