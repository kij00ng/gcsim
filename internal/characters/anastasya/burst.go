package anastasya

import (
	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

// ESTIMATES (no frame data yet).
const (
	burstHitmark = 90
	loveDur      = 20 * 60
	honorSealDur = 14 * 60
)

var burstFrames []int

func init() {
	burstFrames = frames.InitAbilSlice(110)
	burstFrames[action.ActionAttack] = 100
	burstFrames[action.ActionSkill] = 100
	burstFrames[action.ActionDash] = 100
	burstFrames[action.ActionJump] = 100
	burstFrames[action.ActionSwap] = 98
}

func (c *char) ActionReady(a action.Action, p map[string]int) (bool, action.Failure) {
	if a == action.ActionSkill && (c.StatusIsActive(triumphKey) || c.StatusIsActive(doomKey) ||
		(p["hold"] == 0 && c.StatusIsActive(c6HonorKey) && c.honor())) {
		return true, action.NoFailure
	}
	return c.Character.ActionReady(a, p)
}

func (c *char) Burst(p map[string]int) (action.Info, error) {
	tl := c.TalentLvlBurst()
	ap := combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 8)
	if c.honor() {
		c2 := c.c2HonorMult()
		c.QueueCharTask(func() {
			ai := c.sscOrGlimmer("The Evernight Yields to Dawn", burstHonorSSC[tl]*c2, burstHonorSSW[tl]*c2)
			c.Core.QueueAttack(ai, ap, 0, 0)
			c.ExtendStatus(honorKey, honorSealDur) // pauses the Blessing timer
			c.AddStatus(honorBurstKey, honorSealDur, false)
			c.sealOthers()
		}, burstHitmark)
	} else {
		ai := info.AttackInfo{
			ActorIndex: c.Index(),
			Abil:       "To the New World",
			AttackTag:  attacks.AttackTagElementalBurst,
			ICDTag:     attacks.ICDTagElementalBurst,
			ICDGroup:   attacks.ICDGroupDefault,
			StrikeType: attacks.StrikeTypeDefault,
			Element:    attributes.Cryo,
			Durability: 50,
			Mult:       burstLove[tl],
		}
		c.Core.QueueAttack(ai, ap, burstHitmark, burstHitmark)
		c.QueueCharTask(func() {
			if c.StatusIsActive(crownKey) {
				c.ExtendStatus(crownKey, loveDur) // pauses the Crown timer
			}
			c.AddStatus(loveBurstKey, loveDur, false)
			c.glimmerBuff(burstGlimmer[tl])
		}, burstHitmark)
	}
	c.SetCD(action.ActionBurst, 18*60)
	c.ConsumeEnergy(5)
	return action.Info{
		Frames:          frames.NewAbilFunc(burstFrames),
		AnimationLength: burstFrames[action.InvalidAction],
		CanQueueAfter:   burstFrames[action.ActionSwap],
		State:           action.BurstState,
	}, nil
}

// glimmerBuff: To the New World: party Stellar Glimmer reaction DMG +x for 20s.
func (c *char) glimmerBuff(v float64) {
	for _, x := range c.Core.Player.Chars() {
		x.AddReactBonusMod(character.ReactBonusMod{
			Base: modifier.NewBase("anastasya-new-world", loveDur),
			Amount: func(ai info.AttackInfo) float64 {
				if !ai.AttackTag.IsStellar() {
					return 0
				}
				return v
			},
		})
	}
}

// sealOthers: The Evernight Yields to Dawn Seals the other members for 14s; Doom is ready when it ends.
// Sealed members are not blocked from being swapped in (unknown rules); only Accolades and Doom use it.
func (c *char) sealOthers() {
	c.othersSealFrom = c.Core.F
	c.othersSealEnd = c.Core.F + honorSealDur
	c.a1OnSeal(false)
	src := c.othersSealFrom
	c.Core.Tasks.Add(func() {
		if c.othersSealFrom != src {
			return
		}
		c.AddStatus(doomKey, unsealDur, false)
		c.c6OnSealEnd()
	}, honorSealDur)
}

func (c *char) othersSealed() bool { return c.othersSealEnd > c.Core.F }

// swapHooks: leaving the field during To the New World Seals Anastasya until it ends; Triumph is then ready.
// C6 Love: the next swap-in of another member triggers a Triumph-equivalent hit.
func (c *char) swapHooks() {
	c.Core.Events.Subscribe(event.OnCharacterSwap, func(args ...any) {
		prev := args[0].(int)
		next := args[1].(int)
		if prev == c.Index() && c.StatusIsActive(loveBurstKey) && !c.selfSealed {
			c.selfSealed = true
			c.a1OnSeal(true)
			end := c.StatusExpiry(loveBurstKey)
			c.Core.Tasks.Add(func() {
				c.selfSealed = false
				c.selfSealEnd = c.Core.F
				c.AddStatus(triumphKey, unsealDur, false)
			}, end-c.Core.F)
		}
		if next != c.Index() {
			c.c6OnSwapIn()
		}
	}, "anastasya-swap")
}
