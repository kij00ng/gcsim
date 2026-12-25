package venti

import (
	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

var burstFrames []int

const (
	burstSpawn         = 82 // the Stormeye appears, its first tick follows one interval later
	burstInterval      = 24
	burstDuration      = 8 * 60
	burstExtension     = 1 * 60
	burstMaxExtensions = 2
	absorbDuration     = 6 * 60
	a4Delay            = 12
	burstKey           = "venti-stromeye"
)

func init() {
	burstFrames = frames.InitAbilSlice(95) // Q -> N1/CA/E/D
	burstFrames[action.ActionJump] = 94    // Q -> J
	burstFrames[action.ActionSwap] = 93    // Q -> Swap
}

func (c *char) Burst(p map[string]int) (action.Info, error) {
	// reset location
	c.qAbsorb = attributes.NoElement
	player := c.Core.Combat.Player()
	c.qPos = info.CalcOffsetPoint(player.Pos(), info.Point{Y: 5}, player.Direction())
	c.absorbCheckLocation = combat.NewBoxHitOnTarget(c.qPos, info.Point{Y: -1}, 2.5, 2.5)

	// 8 second duration, tick every .4 second
	c.aiBurst = info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       "Wind's Grand Ode",
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagElementalBurstAnemo,
		ICDGroup:   attacks.ICDGroupVenti,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Anemo,
		Durability: 25,
		Mult:       burstDot[c.TalentLvlBurst()],
	}

	c.aiAbsorb = c.aiBurst
	c.aiAbsorb.Abil = "Wind's Grand Ode (Absorbed)"
	c.aiAbsorb.Mult = burstAbsorbDot[c.TalentLvlBurst()]
	c.aiAbsorb.Element = attributes.NoElement

	src := c.Core.F
	c.burstSrc = src
	c.burstEnd = src + burstSpawn + burstDuration
	c.burstExtensions = 0
	c.absorbTicking = false
	c.Core.Tasks.Add(func() {
		c.AddStatus(burstKey, burstDuration, false)
	}, burstSpawn)

	c.c2OnBurst()
	c.c4Hexerei()

	// snapshot is around cd frame and 1st tick?
	c.Core.Tasks.Add(func() {
		c.snapBurst = c.Snapshot(&c.aiBurst)
		c.snapAbsorb = c.Snapshot(&c.aiAbsorb)
	}, 104)

	// starts at 106 with 24f interval between ticks. 20 total, 22 or 25 if extended
	c.Core.Tasks.Add(c.burstTick(src), burstSpawn+burstInterval)

	// Infusion usually occurs after 4 ticks of anemo according to KQM library
	c.Core.Tasks.Add(c.absorbCheckQ(src), burstSpawn+burstInterval*4)

	if c.Base.Ascension >= 4 {
		c.Core.Tasks.Add(c.a4, burstSpawn+burstDuration+a4Delay)
	}

	c.SetCDWithDelay(action.ActionBurst, 15*60, 81)
	c.ConsumeEnergy(84)

	return action.Info{
		Frames:          frames.NewAbilFunc(burstFrames),
		AnimationLength: burstFrames[action.InvalidAction],
		CanQueueAfter:   burstFrames[action.ActionSwap], // earliest cancel
		State:           action.BurstState,
	}, nil
}

func (c *char) burstTick(src int) func() {
	return func() {
		if c.burstSrc != src || c.Core.F > c.burstEnd {
			return
		}
		ai := c.aiBurst
		ai.Mult *= c.hexBurstMult()
		c.Core.QueueAttackWithSnap(ai, c.snapBurst, combat.NewCircleHitOnTarget(c.qPos, nil, 4), 0, c.makeC6CB(attributes.Anemo))
		c.Core.Tasks.Add(c.burstTick(src), burstInterval)
	}
}

// 24f interval between ticks. 15 total, the first one right away
func (c *char) absorbTick(src int) func() {
	return func() {
		if c.burstSrc != src {
			return
		}
		if c.Core.F+burstInterval > c.absorbEnd {
			c.absorbTicking = false
			return
		}
		ai := c.aiAbsorb
		ai.Mult *= c.hexBurstMult()
		c.Core.QueueAttackWithSnap(ai, c.snapAbsorb, combat.NewCircleHitOnTarget(c.qPos, nil, 6), 0, c.makeC6CB(c.qAbsorb))
		c.Core.Tasks.Add(c.absorbTick(src), burstInterval)
	}
}

// Extending the Stormeye only prolongs the absorbed ticks if it has absorbed an element by then. If their own 6s are
// already over, they come back for the 1s.
func (c *char) extendAbsorbedTicks() {
	if c.qAbsorb == attributes.NoElement {
		return
	}
	if c.absorbTicking {
		c.absorbEnd += burstExtension
		return
	}
	c.absorbTicking = true
	c.absorbEnd = c.Core.F + burstInterval + burstExtension
	c.Core.Tasks.Add(c.absorbTick(c.burstSrc), burstInterval)
}

func (c *char) absorbCheckQ(src int) func() {
	return func() {
		if c.burstSrc != src || c.Core.F >= c.burstEnd {
			return
		}
		c.qAbsorb = c.Core.Combat.AbsorbCheck(c.Index(), c.absorbCheckLocation, attributes.Pyro, attributes.Hydro, attributes.Electro, attributes.Cryo)
		if c.qAbsorb != attributes.NoElement {
			c.aiAbsorb.Element = c.qAbsorb
			switch c.qAbsorb {
			case attributes.Pyro:
				c.aiAbsorb.ICDTag = attacks.ICDTagElementalBurstPyro
			case attributes.Hydro:
				c.aiAbsorb.ICDTag = attacks.ICDTagElementalBurstHydro
			case attributes.Electro:
				c.aiAbsorb.ICDTag = attacks.ICDTagElementalBurstElectro
			case attributes.Cryo:
				c.aiAbsorb.ICDTag = attacks.ICDTagElementalBurstCryo
			}
			// trigger dmg ticks here
			c.absorbTicking = true
			c.absorbEnd = c.Core.F + absorbDuration
			c.absorbTick(src)()
			return
		}
		// otherwise queue up
		c.Core.Tasks.Add(c.absorbCheckQ(src), 18)
	}
}
