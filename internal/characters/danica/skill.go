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

// Measured in release videos (60fps) and in C0 recordings. "Swap" is the frame the other members' names light up in the
// party list; the quickest real swaps follow 3-5f later.
//   - E: hit 24f, cooldown starts at 20f, Burst icon lights up at 34f (the quickest real Burst 40-43f), hit to N1 hit
//     36f, swap 45-46f in six of eleven casts (43f without an enemy, 49-50f right after another hit, 39f when a Normal
//     Attack was started). KQM's kqmsim also uses 34f for Burst, dash and jump.
//   - Will to Purge: hit 44f, purge to purge and Burst 59-60f, swap 73-75f in 16 of 22 (the others hit 6-8f later and
//     open at 78-87f), dash 80f (mashed in seven casts: 80, 80, 84, 84, 84, 85, 85f). Purge hit to the next Normal
//     Attack hit: 58f for N3 (+40% attack speed), 61-62f for N4 (+60%).
//   - Will to Protect: swap-in to hit 42f (reaction text at 41-44f in four swap-ins, the number about 10f later), Burst
//     59-60f, swap 72-73f, N1 and E 75f.
//
// Ability config: E and Will to Protect share a 16s particle cooldown per enemy, E and the coordinated attack have no ICD.
//
// ESTIMATE: jump after Will to Purge (same as dash), Will to Purge into N1 or N2, dash and jump after Will to Protect.
const (
	skillHitmark   = 24
	purgeHitmark   = 44
	protectHitmark = 42
	skillCD        = 18 * 60
	skillCDStart   = 20
	particleCount  = 5
	particleICD    = 16 * 60
	particleICDKey = "danica-particle-icd"
	edictHold      = 15 // C2: a Normal Attack held for 0.25s becomes a Will to Purge
)

var (
	skillFrames   []int
	purgeFrames   []int
	protectFrames []int

	// Will to Purge into the next Normal Attack, by the step of the string it continues with
	purgeAttackFrames = []int{81, 81, 75, 82}
)

func init() {
	skillFrames = frames.InitAbilSlice(46)
	skillFrames[action.ActionAttack] = 36
	skillFrames[action.ActionBurst] = 34
	skillFrames[action.ActionDash] = 34
	skillFrames[action.ActionJump] = 34
	skillFrames[action.ActionSwap] = 45

	purgeFrames = frames.InitAbilSlice(81)
	purgeFrames[action.ActionSkill] = 59
	purgeFrames[action.ActionBurst] = 59
	purgeFrames[action.ActionDash] = 80
	purgeFrames[action.ActionJump] = 80
	purgeFrames[action.ActionSwap] = 74

	// the animation starts 1f after the swap-in (see protect), so these are the measured values - 1
	protectFrames = frames.InitAbilSlice(74)
	protectFrames[action.ActionBurst] = 59
	protectFrames[action.ActionDash] = 59
	protectFrames[action.ActionJump] = 59
	protectFrames[action.ActionSwap] = 71
}

func (c *char) Skill(p map[string]int) (action.Info, error) {
	if c.holdPurge(p) {
		c.DeleteStatus(edictKey)
		c.resetChorus()
		return c.purge(1.5, edictHold), nil
	}
	if c.canPurge() {
		return c.purge(1, 0), nil
	}
	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       "Scouring Anchor",
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagNone,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeBlunt,
		PoiseDMG:   75,
		Element:    attributes.Electro,
		Durability: 25,
		Mult:       skill[c.TalentLvlSkill()],
	}
	c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 5), skillHitmark, skillHitmark, c.particleCB)
	c.QueueCharTask(c.summonAnchor, skillHitmark)
	c.SetCDWithDelay(action.ActionSkill, skillCD, skillCDStart)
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
	c.will = 0
	c.leaveForm()
	c.DeleteStatus(protectCDKey) // a new Anchor from E makes Will to Protect available again
	c.placeAnchor()
}

// placeAnchor puts out a new Storm Anchor or resets the duration of the one that is out.
func (c *char) placeAnchor() {
	isNew := !c.anchorActive()
	c.AddStatus(anchorKey, anchorDur, false)
	c.resetChorus()
	if isNew {
		c.anchorSrc = c.Core.F
		c.shredTick(c.anchorSrc)()
	}
}

func (c *char) particleCB(a info.AttackCB) {
	if a.Target.Type() != info.TargettableEnemy || c.StatusIsActive(particleICDKey) {
		return
	}
	c.AddStatus(particleICDKey, particleICD, true)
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

// purge: Will to Purge (on-field, full Will) -> Maid: Cleaner. The C2 hold version deals 150% DMG and starts hold frames
// later.
func (c *char) purge(mult float64, hold int) action.Info {
	c.will = 0
	ai := c.sscAI("Will to Purge", purge[c.TalentLvlSkill()]*mult)
	c.enterCleaner()
	// Rite (Cleaner): Will to Purge DMG +x. Treated as a multiplier on the hit (ESTIMATE: direct reaction hits
	// ignore DMG%, so the exact stacking is unknown).
	if c.rite() {
		ai.Mult *= 1 + burstPurgeBonus[c.TalentLvlBurst()]*c.c1Mult
	}
	snapCB := c.c6PurgeCrit()
	c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.PrimaryTarget(), nil, 5), purgeHitmark+hold, purgeHitmark+hold, snapCB)
	c.purges++
	if c.purges >= maxPurges {
		src := c.anchorSrc
		c.QueueCharTask(func() { c.breakAnchor(src) }, purgeHitmark+hold+1)
	}
	c.c1OnSpecial()
	c.Core.Log.NewEvent("danica will to purge", glog.LogCharacterEvent, c.Index()).Write("purges", c.purges)
	return action.Info{
		Frames: func(next action.Action) int {
			if next == action.ActionAttack {
				return purgeAttackFrames[c.nextHit()] + hold
			}
			return purgeFrames[next] + hold
		},
		AnimationLength: purgeAttackFrames[normalHitNum-1] + hold,
		CanQueueAfter:   purgeFrames[action.ActionSkill] + hold,
		State:           action.SkillState,
	}
}

// breakAnchor: the 5th Will to Purge breaks the Storm Anchor and ends the Cleaner form.
func (c *char) breakAnchor(src int) {
	if c.anchorSrc != src {
		return
	}
	c.DeleteStatus(anchorKey)
	c.will = 0
	c.leaveForm()
}

func (c *char) enterCleaner() {
	if c.form == formCleaner {
		return
	}
	c.leaveForm()
	c.form = formCleaner
	c.fillWill()
	c.c4OnCleaner()
}

// protect: Will to Protect (swap-in, full Will) -> Maid: Royal Guard with the Royal Aegis. It resets the Anchor's
// duration, puts out an Anchor if there is none (C2) and locks Danica in its animation.
func (c *char) protect() {
	c.will = 0
	c.AddStatus(protectCDKey, protectCD, false)
	if c.form == formCleaner {
		c.leaveForm() // C2
	}
	c.form = formGuard
	c.placeAnchor()
	ai := c.sscAI("Will to Protect", protect[c.TalentLvlSkill()])
	c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 6), protectHitmark, protectHitmark, c.particleCB)
	c.addAegis(anchorDur)
	c.c1OnSpecial()
	c.Core.Log.NewEvent("danica will to protect", glog.LogCharacterEvent, c.Index())

	// the swap action is still being ticked here, so take over the animation on the next frame
	c.protectF = c.Core.F
	c.Core.Tasks.Add(func() {
		if c.Core.Player.Active() != c.Index() {
			return
		}
		c.Core.Player.SetActionUsed(c.Index(), action.ActionSkill, &action.Info{
			Frames:              frames.NewAbilFunc(protectFrames),
			AnimationLength:     protectFrames[action.InvalidAction],
			CanQueueAfter:       protectFrames[action.ActionBurst],
			State:               action.SkillState,
			FramePausedOnHitlag: c.FramePausedOnHitlag,
		})
	}, 1)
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

// leaveForm: the Rite enhancements and the Aegis end together with the form.
func (c *char) leaveForm() {
	if c.form != formNone {
		c.DeleteStatus(burstBuffKey)
	}
	if c.aegis != nil {
		c.aegis.Expires = c.Core.F
		c.aegis = nil
	}
	c.purges = 0
	c.form = formNone
}

func (c *char) inGuard() bool { return c.form == formGuard && c.anchorActive() }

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
		if c.form != formCleaner && !c.StatusIsActive(willOtherKey) {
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
			ICDTag:     attacks.ICDTagNone,
			ICDGroup:   attacks.ICDGroupDefault,
			StrikeType: attacks.StrikeTypeDefault,
			Element:    attributes.Electro,
			Durability: 25,
			Mult:       anchorCoord[c.TalentLvlSkill()],
		}
		trg := args[0].(info.Target)
		c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(trg, nil, 4), 0, 10)
	}, "danica-anchor-hit")

	c.Core.Events.Subscribe(event.OnTick, func(...any) {
		if c.form != formNone && !c.anchorActive() {
			c.leaveForm()
		}
		c.fillWill()
	}, "danica-form-tick")
}

// swapHooks: Will to Protect on swap-in with full Will. The Cleaner form stays for the rest of the Anchor, so it
// blocks Will to Protect. The first swap-in at C2 needs neither the Will nor the Anchor and ends the Cleaner form.
func (c *char) swapHooks() {
	c.Core.Events.Subscribe(event.OnCharacterSwap, func(args ...any) {
		prev := args[0].(int)
		next := args[1].(int)
		if prev == c.Index() {
			c.c4OnLeaveField()
			c.DeleteStatus(edictKey)
		}
		if next == c.Index() && c.entry {
			c.entry = false
			c.protect()
			c.AddStatus(edictKey, edictDur, false)
			return
		}
		if next != c.Index() || !c.anchorActive() || !c.willFull() || c.form == formCleaner || c.StatusIsActive(protectCDKey) {
			return
		}
		c.protect()
	}, "danica-swap")
}
