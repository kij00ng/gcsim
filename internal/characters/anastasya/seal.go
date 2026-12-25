package anastasya

import (
	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

const (
	loveSealGauge  = 100
	honorSealGauge = 120
	sealTick       = 12 // frames per point
	glimmerSeal    = 2  // Love: points per Stellar Glimmer hit
)

func (c *char) sealInit() {
	c.Core.Events.Subscribe(event.OnCharacterSwap, func(args ...any) {
		prev := args[0].(int)
		next := args[1].(int)
		if prev == c.Index() {
			c.endHonor()
			if c.loveToSeal && c.StatusIsActive(loveBurstKey) {
				c.startSeal(true, loveSealGauge)
			}
			c.loveToSeal = false
		}
		if next == c.Index() {
			if c.StatusIsActive(triumphKey) {
				c.entranceTriumph()
			}
			return
		}
		c.c6OnSwapIn()
	}, "anastasya-swap")

	c.Core.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		if c.sealGauge <= 0 || !c.sealSelf {
			return
		}
		if args[1].(*info.AttackEvent).Info.AttackTag.IsStellar() {
			c.lowerSeal(glimmerSeal)
		}
	}, "anastasya-seal")
}

// entranceTriumph: the swap action is still being ticked here, so the animation is taken over on the next frame.
func (c *char) entranceTriumph() {
	c.DeleteStatus(triumphKey)
	c.queueTriumph("Palestar Edict: Triumph", 1)
	c.triumphF = c.Core.F
	c.Core.Log.NewEvent("anastasya triumph on entrance", glog.LogCharacterEvent, c.Index())
	c.Core.Tasks.Add(func() {
		if c.Core.Player.Active() != c.Index() {
			return
		}
		c.Core.Player.SetActionUsed(c.Index(), action.ActionSkill, &action.Info{
			Frames:              frames.NewAbilFunc(triumphFrames),
			AnimationLength:     triumphFrames[action.InvalidAction],
			CanQueueAfter:       triumphFrames[action.ActionDash],
			State:               action.SkillState,
			FramePausedOnHitlag: c.FramePausedOnHitlag,
		})
	}, 1)
}

// sealOthers: The Evernight Yields to Dawn Seals the other members, for as long as it lasts.
func (c *char) sealOthers() {
	c.doomsReady = 0
	c.doomStage = 0
	if len(c.Core.Player.Chars()) == 1 {
		return
	}
	c.startSeal(false, honorSealGauge)
	src := c.sealSrc
	c.Core.Tasks.Add(func() {
		if c.sealSrc == src {
			c.endHonorSeal()
		}
	}, honorSealDur)
}

func (c *char) startSeal(self bool, gauge float64) {
	c.sealGauge = gauge
	c.sealSelf = self
	c.sealSrc = c.Core.F
	for i, x := range c.Core.Player.Chars() {
		if (i == c.Index()) == self {
			x.Sealed = true
		}
	}
	c.Core.Log.NewEvent("anastasya seal", glog.LogCharacterEvent, c.Index()).Write("self", self)
	c.Core.Tasks.Add(c.sealTicker(c.sealSrc), sealTick)
}

func (c *char) sealTicker(src int) func() {
	return func() {
		if c.sealSrc != src || c.sealGauge <= 0 {
			return
		}
		c.lowerSeal(1)
		c.Core.Tasks.Add(c.sealTicker(src), sealTick)
	}
}

func (c *char) honorSealHit(points float64) {
	if c.sealGauge > 0 && !c.sealSelf {
		c.lowerSeal(points)
	}
}

// endHonorSeal: the Seal ends with The Evernight Yields to Dawn or with the Blessing of Honor.
func (c *char) endHonorSeal() {
	if c.sealGauge > 0 && !c.sealSelf {
		c.unseal(false)
	}
}

func (c *char) lowerSeal(points float64) {
	c.sealGauge -= points
	if c.sealGauge <= 0 {
		c.unseal(true)
	}
}

// unseal: only a Seal whose gauge ran out (broken) allows Triumph or Doom.
func (c *char) unseal(broken bool) {
	c.sealGauge = 0
	n := 0
	for i, x := range c.Core.Player.Chars() {
		if x.Sealed {
			x.Sealed = false
			c.sealEnd[i] = c.Core.F
			n++
		}
	}
	c.Core.Log.NewEvent("anastasya unsealed", glog.LogCharacterEvent, c.Index()).
		Write("self", c.sealSelf).
		Write("broken", broken).
		Write("sealed_for", c.Core.F-c.sealSrc)
	if c.sealSelf {
		if left := c.triumphEnd - c.Core.F; left > 0 {
			c.AddStatus(triumphKey, left, false)
		}
		return
	}
	if broken {
		c.doomsReady = min(n, maxDooms)
	}
	c.DeleteStatus(c6HonorTapKey)
}
