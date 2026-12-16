package danica

import (
	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/shield"
)

// ESTIMATES (no frame data yet).
const (
	skillHitmark   = 24
	purgeHitmark   = 30
	protectHitmark = 18
	skillCD        = 18 * 60
	particleCount  = 4
	particleICDKey = "danica-particle-icd"
)

var (
	skillFrames []int
	purgeFrames []int
)

func init() {
	skillFrames = frames.InitAbilSlice(46)
	skillFrames[action.ActionAttack] = 40
	skillFrames[action.ActionBurst] = 40
	skillFrames[action.ActionDash] = 30
	skillFrames[action.ActionJump] = 30
	skillFrames[action.ActionSwap] = 38

	purgeFrames = frames.InitAbilSlice(55)
	purgeFrames[action.ActionAttack] = 48
	purgeFrames[action.ActionBurst] = 48
	purgeFrames[action.ActionDash] = 36
	purgeFrames[action.ActionJump] = 36
	purgeFrames[action.ActionSwap] = 46
}

func (c *char) Skill(p map[string]int) (action.Info, error) {
	if c.anchorActive() && c.willFull() {
		return c.purge(1), nil
	}
	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       "Scouring Anchor",
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagElementalArt,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeBlunt,
		PoiseDMG:   75,
		Element:    attributes.Electro,
		Durability: 25,
		Mult:       skill[c.TalentLvlSkill()],
	}
	c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 5), skillHitmark, skillHitmark, c.particleCB)
	c.QueueCharTask(c.summonAnchor, skillHitmark)
	c.SetCDWithDelay(action.ActionSkill, skillCD, skillHitmark)
	return action.Info{
		Frames:          frames.NewAbilFunc(skillFrames),
		AnimationLength: skillFrames[action.InvalidAction],
		CanQueueAfter:   skillFrames[action.ActionDash],
		State:           action.SkillState,
	}, nil
}

// summonAnchor: a recast while the Anchor is out does not refresh it (kit text).
func (c *char) summonAnchor() {
	if c.anchorActive() {
		return
	}
	c.AddStatus(anchorKey, anchorDur, false)
	c.anchorSrc = c.Core.F
	c.will = 0
	c.c2OnAnchor()
	c.shredTick(c.anchorSrc)()
}

func (c *char) particleCB(a info.AttackCB) {
	if a.Target.Type() != info.TargettableEnemy || c.StatusIsActive(particleICDKey) {
		return
	}
	c.AddStatus(particleICDKey, 3*60, true)
	c.Core.QueueParticle(c.Base.Key.String(), particleCount, attributes.Electro, c.ParticleDelay)
}

func (c *char) sscAI(abil string, mult float64) info.AttackInfo {
	return info.AttackInfo{
		ActorIndex:       c.Index(),
		Abil:             abil + stellarLabel,
		AttackTag:        attacks.AttackTagDirectStellarConduct,
		ICDTag:           attacks.ICDTagNone,
		ICDGroup:         attacks.ICDGroupDefault,
		StrikeType:       attacks.StrikeTypeDefault,
		Element:          attributes.Electro,
		Mult:             mult,
		IgnoreDefPercent: 1,
	}
}

// purge: Will to Purge (on-field, full Will) -> Maid: Cleaner. mult scales the DMG (C2 hold version: 1.5).
func (c *char) purge(mult float64) action.Info {
	c.will = 0
	ai := c.sscAI("Will to Purge", purge[c.TalentLvlSkill()]*mult)
	c.enterCleaner()
	// Rite (Cleaner): Will to Purge DMG +x. Treated as a multiplier on the hit (ESTIMATE: direct reaction hits
	// ignore DMG%, so the exact stacking is unknown).
	if c.StatusIsActive(burstBuffKey) {
		ai.Mult *= 1 + burstPurgeBonus[c.TalentLvlBurst()]*c.c1Mult
	}
	snapCB := c.c6PurgeCrit()
	c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.PrimaryTarget(), nil, 5), purgeHitmark, purgeHitmark, snapCB)
	c.purgeStacks = min(c.purgeStacks+1, 3)
	c.c1OnSpecial()
	c.Core.Log.NewEvent("danica will to purge", glog.LogCharacterEvent, c.Index()).Write("a4_stacks", c.purgeStacks)
	return action.Info{
		Frames:          frames.NewAbilFunc(purgeFrames),
		AnimationLength: purgeFrames[action.InvalidAction],
		CanQueueAfter:   purgeFrames[action.ActionDash],
		State:           action.SkillState,
	}
}

func (c *char) enterCleaner() {
	if c.form == formCleaner {
		return
	}
	c.leaveForm()
	c.form = formCleaner
	c.purgeStacks = 0
	if c.StatusIsActive(burstBuffKey) {
		c.will = willMax // Rite: Cleaner fills Will to Cleanse
	}
	c.c4OnCleaner()
}

// protect: Will to Protect (swap-in, full Will) -> Maid: Royal Guard with the Royal Aegis.
func (c *char) protect() {
	c.will = 0
	c.AddStatus(protectCDKey, protectCD, false)
	c.leaveForm()
	c.form = formGuard
	c.AddStatus(guardKey, guardDur, false)
	ai := c.sscAI("Will to Protect", protect[c.TalentLvlSkill()])
	c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 6), protectHitmark, protectHitmark)
	c.addAegis(guardDur)
	c.c1OnSpecial()
	c.a4OnProtect()
	c.Core.Log.NewEvent("danica will to protect", glog.LogCharacterEvent, c.Index())
}

func (c *char) addAegis(dur int) {
	tl := c.TalentLvlSkill()
	c.aegis = &shield.Tmpl{
		ActorIndex: c.Index(),
		Target:     -1,
		Src:        c.Core.F,
		ShieldType: shield.DanicaAegis,
		Name:       "Royal Aegis",
		HP:         shieldPct[tl]*c.TotalAtk() + shieldFlat[tl],
		Ele:        attributes.Electro,
		Expires:    c.Core.F + dur,
	}
	c.Core.Player.Shields.Add(c.aegis)
}

func (c *char) leaveForm() {
	switch c.form {
	case formGuard:
		c.DeleteStatus(guardKey)
	case formCleaner:
		c.purgeStacks = 0
	}
	if c.aegis != nil {
		c.aegis.Expires = c.Core.F
		c.aegis = nil
	}
	c.form = formNone
}

func (c *char) inGuard() bool { return c.form == formGuard && c.StatusIsActive(guardKey) }

// anchorHooks: coordinated attack and Will from other characters' Electro/Cryo hits; form expiry.
func (c *char) anchorHooks() {
	c.Core.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		ae := args[1].(*info.AttackEvent)
		if !c.anchorActive() || ae.Info.ActorIndex == c.Index() {
			return
		}
		if ae.Info.ActorIndex != c.Core.Player.Active() {
			return
		}
		if ae.Info.Element != attributes.Electro && ae.Info.Element != attributes.Cryo {
			return
		}
		if !c.StatusIsActive(willOtherKey) {
			c.AddStatus(willOtherKey, willOtherICD, false)
			c.addWill(willOtherHit)
		}
		if c.StatusIsActive(coordICDKey) {
			return
		}
		c.AddStatus(coordICDKey, coordICD, false)
		ai := info.AttackInfo{
			ActorIndex: c.Index(),
			Abil:       "Storm Anchor Coordinated Attack",
			AttackTag:  attacks.AttackTagElementalArt,
			ICDTag:     attacks.ICDTagElementalArt,
			ICDGroup:   attacks.ICDGroupDefault,
			StrikeType: attacks.StrikeTypeDefault,
			Element:    attributes.Electro,
			Durability: 25,
			Mult:       anchorCoord[c.TalentLvlSkill()],
		}
		trg := args[0].(info.Target)
		c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(trg, nil, 3), 0, 10)
	}, "danica-anchor-hit")

	c.Core.Events.Subscribe(event.OnTick, func(...any) {
		if c.form == formGuard && !c.StatusIsActive(guardKey) {
			c.leaveForm()
		}
	}, "danica-form-tick")
}

// swapHooks: Will to Protect on swap-in with full Will; Cleaner ends when Danica leaves the field.
func (c *char) swapHooks() {
	c.Core.Events.Subscribe(event.OnCharacterSwap, func(args ...any) {
		prev := args[0].(int)
		next := args[1].(int)
		if prev == c.Index() && c.form == formCleaner {
			c.leaveForm()
		}
		if next != c.Index() {
			return
		}
		if !c.anchorActive() || c.StatusIsActive(protectCDKey) {
			return
		}
		if c.willFull() || c.c2Protect() {
			c.protect()
		}
	}, "danica-swap")
}
