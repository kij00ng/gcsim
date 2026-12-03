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
	skillHoldExtra  = 12 // measured: hold E lands 43f after the press (2 solo tries)
	coreDur         = 25 * 60
	coreInterval    = 88 // Steady State core attack interval: 1.46s, 17 hits per 25s core (3 cores, user recording 2026-11-29)
	particleICDKey  = "mitya-particle-icd"
	particleCount   = 5 // measured 2026-11-29: burst gauge rise after one short E, 3 tries, ER 138%
	particleICDTime = 10 * 60
	switchWindow    = 6 * 60
	switchICDKey    = "mitya-core-switch-icd"
	switchICD       = 90
	switchFrames    = 2 // switching has no animation
)

var skillFrames []int

func init() {
	skillFrames = frames.InitAbilSlice(45)
	skillFrames[action.ActionAttack] = 38
	skillFrames[action.ActionCharge] = 38
	skillFrames[action.ActionBurst] = 40
	// Measured 2026-11-29 (tap, 3 tries each): E -> dash 37-44f, E -> swap 34-36f.
	skillFrames[action.ActionDash] = 40
	skillFrames[action.ActionJump] = 40
	skillFrames[action.ActionSwap] = 35
}

// Skill: tap creates a Detection Core: Steady State, hold (hold=1) creates a Detection Core: Overload.
func (c *char) Skill(p map[string]int) (action.Info, error) {
	if p["change"] > 0 {
		if !c.canSwitchCore() {
			// the window closed (6s) or the switch is on its 1.5s cooldown: nothing happens
			c.Core.Log.NewEvent("mitya core switch missed", glog.LogCharacterEvent, c.Index())
			return action.Info{
				Frames:          func(action.Action) int { return 1 },
				AnimationLength: 1,
				CanQueueAfter:   1,
				State:           action.Idle,
			}, nil
		}
		return c.switchCore()
	}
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
		CanQueueAfter:   skillFrames[action.ActionSwap] + extra,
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
		c.startCoreAttack()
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

// canSwitchCore (skill[change=1]): tapping the skill again within 6s of creating a core switches its state (once per 1.5s).
func (c *char) canSwitchCore() bool {
	return c.core != coreNone && c.Core.F-c.coreSrc <= switchWindow && !c.StatusIsActive(switchICDKey)
}

func (c *char) switchCore() (action.Info, error) {
	c.AddStatus(switchICDKey, switchICD, false)
	if c.core == coreSteady {
		c.core = coreOverload
	} else {
		c.core = coreSteady
		c.startCoreAttack()
	}
	c.Core.Log.NewEvent("mitya switches detection core", glog.LogCharacterEvent, c.Index()).Write("state", int(c.core))
	return action.Info{
		Frames:          func(action.Action) int { return switchFrames },
		AnimationLength: switchFrames,
		CanQueueAfter:   switchFrames,
		State:           action.SkillState,
	}, nil
}

func (c *char) startCoreAttack() {
	c.coreAtkSrc = c.Core.F
	c.coreAttack(c.coreAtkSrc)
}

func (c *char) coreAttack(src int) {
	c.Core.Tasks.Add(func() {
		if c.coreAtkSrc != src || c.core != coreSteady {
			return
		}
		// Every core hit applies Electro: in-game the reaction tracker shows 25-26 Stellar-Conduct
		// reactions from Mitya in 60s with him mostly off-field, about one per core hit. The shared
		// Elemental Art ICD would allow only every other hit (about 13-15 per 60s).
		ai := info.AttackInfo{
			ActorIndex: c.Index(),
			Abil:       "Steady State Core",
			AttackTag:  attacks.AttackTagElementalArt,
			ICDTag:     attacks.ICDTagNone,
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
