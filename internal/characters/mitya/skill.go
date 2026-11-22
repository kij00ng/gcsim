package mitya

import (
	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

const (
	skillCD         = 18 * 60
	skillHitmark    = 32 // measured (tap)
	skillHoldExtra  = 12 // ESTIMATE
	coreDur         = 25 * 60
	coreInterval    = 3 * 60 // Steady State core attack interval, ~3s in the recording
	particleICDKey  = "mitya-particle-icd"
	particleCount   = 4 // ESTIMATE
	particleICDTime = 10 * 60
)

var skillFrames []int

func init() {
	skillFrames = frames.InitAbilSlice(45)
	skillFrames[action.ActionAttack] = 38
	skillFrames[action.ActionCharge] = 38
	skillFrames[action.ActionBurst] = 40
	skillFrames[action.ActionDash] = 30
	skillFrames[action.ActionJump] = 30
	skillFrames[action.ActionSwap] = 36
}

// Skill: tap creates a Detection Core: Steady State, hold (hold=1) creates a Detection Core: Overload.
func (c *char) Skill(p map[string]int) (action.Info, error) {
	hold := p["hold"] > 0
	extra := 0
	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       "Principle: Variable Detection (Tap)",
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagElementalArt,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Electro,
		Durability: 25,
		Mult:       skillTap[c.TalentLvlSkill()],
	}
	state := coreSteady
	if hold {
		extra = skillHoldExtra
		ai.Abil = "Principle: Variable Detection (Hold)"
		ai.Mult = skillHold[c.TalentLvlSkill()]
		state = coreOverload
	}
	hm := skillHitmark + extra
	c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 5), hm, hm, c.particleCB)
	c.QueueCharTask(func() { c.createCore(state) }, hm)
	c.SetCDWithDelay(action.ActionSkill, skillCD, hm)

	return action.Info{
		Frames:          func(next action.Action) int { return skillFrames[next] + extra },
		AnimationLength: skillFrames[action.InvalidAction] + extra,
		CanQueueAfter:   skillFrames[action.ActionDash] + extra,
		State:           action.SkillState,
	}, nil
}

func (c *char) createCore(state coreState) {
	c.removeCore()
	src := c.Core.F
	c.core = state
	c.coreSrc = src
	c.coreConsumed = 0
	if c.Base.Cons >= 1 {
		c.addBeacon("c1-skill")
	}
	c.Core.Log.NewEvent("mitya creates detection core", glog.LogCharacterEvent, c.Index()).Write("state", int(state))
	if state == coreSteady {
		c.coreAttack(src)
	}
	c.Core.Tasks.Add(func() {
		if c.coreSrc == src {
			c.removeCore()
		}
	}, coreDur)
}

// removeCore: a Steady State core that expires or is replaced detonates all carried beacons.
func (c *char) removeCore() {
	if c.core == coreNone {
		return
	}
	if c.core == coreSteady {
		n := c.beaconCount()
		for i := 0; i < n; i++ {
			c.takeBeacon()
		}
		if n > 0 {
			c.sscHit("Steady State Core Detonation", coreDetonate[c.TalentLvlSkill()]*float64(n)*c.c6SteadyMult(), c.coreArea(), 0)
		}
	}
	c.core = coreNone
	c.coreSrc = -1
}

func (c *char) coreAttack(src int) {
	c.Core.Tasks.Add(func() {
		if c.coreSrc != src || c.core != coreSteady {
			return
		}
		ai := info.AttackInfo{
			ActorIndex: c.Index(),
			Abil:       "Steady State Core",
			AttackTag:  attacks.AttackTagElementalArt,
			ICDTag:     attacks.ICDTagElementalArt,
			ICDGroup:   attacks.ICDGroupDefault,
			StrikeType: attacks.StrikeTypeDefault,
			Element:    attributes.Electro,
			Durability: 25,
			Mult:       coreDmg[c.TalentLvlSkill()] * c.c6SteadyMult(),
		}
		c.Core.QueueAttack(ai, c.coreArea(), 0, 0)
		c.coreAttack(src)
	}, coreInterval)
}

// coreConsumeHit: a Steady State core consumes a beacon created at full capacity.
func (c *char) coreConsumeHit() {
	c.onBeaconConsumed()
	c.sscHit("Steady State Core Beacon", coreConsume[c.TalentLvlSkill()]*c.c6SteadyMult(), c.coreArea(), 0)
}

func (c *char) particleCB(a info.AttackCB) {
	if a.Target.Type() != info.TargettableEnemy || c.StatusIsActive(particleICDKey) {
		return
	}
	c.AddStatus(particleICDKey, particleICDTime, false)
	c.Core.QueueParticle(c.Base.Key.String(), particleCount, attributes.Electro, c.ParticleDelay)
}
