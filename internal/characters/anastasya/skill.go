package anastasya

import (
	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

// ESTIMATES (no frame data yet).
const (
	tapHitmark     = 20
	holdHitmark    = 40
	skillCD        = 15 * 60
	crownDur       = 20 * 60
	honorDur       = 15 * 60
	crownInterval  = 2 * 60
	crownGap       = 12 // second hit of a Crown attack
	particleCount  = 4
	particleICDKey = "anastasya-particle-icd"
	triumphHitmark = 30
)

var (
	tapFrames     []int
	holdFrames    []int
	triumphFrames []int
	doomFrames    []int
	doomHitmarks  = []int{20, 30, 40, 50, 60, 80, 100, 125}
)

func init() {
	tapFrames = frames.InitAbilSlice(36)
	tapFrames[action.ActionAttack] = 30
	tapFrames[action.ActionBurst] = 30
	tapFrames[action.ActionDash] = 24
	tapFrames[action.ActionJump] = 24
	tapFrames[action.ActionSwap] = 28

	holdFrames = frames.InitAbilSlice(60)
	holdFrames[action.ActionAttack] = 52
	holdFrames[action.ActionBurst] = 52
	holdFrames[action.ActionDash] = 46
	holdFrames[action.ActionJump] = 46
	holdFrames[action.ActionSwap] = 50

	triumphFrames = frames.InitAbilSlice(50)
	triumphFrames[action.ActionSwap] = 45

	doomFrames = frames.InitAbilSlice(140)
	doomFrames[action.ActionSwap] = 132
}

func (c *char) Skill(p map[string]int) (action.Info, error) {
	if c.StatusIsActive(triumphKey) {
		return c.triumph(1), nil
	}
	if c.StatusIsActive(doomKey) {
		return c.doom(), nil
	}
	if p["hold"] == 0 && c.c6HonorTap() {
		return action.Info{
			Frames:          frames.NewAbilFunc(tapFrames),
			AnimationLength: tapFrames[action.InvalidAction],
			CanQueueAfter:   tapFrames[action.ActionDash],
			State:           action.SkillState,
		}, nil
	}
	hold := p["hold"] != 0
	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       "Polestar's Divine Judgment (Tap)",
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagElementalArt,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Cryo,
		Durability: 25,
		Mult:       skillTap[c.TalentLvlSkill()],
	}
	hm := tapHitmark
	f := tapFrames
	if hold {
		ai.Abil = "Polestar's Divine Judgment (Hold)"
		ai.AttackTag = attacks.AttackTagElementalArtHold
		ai.Mult = skillHold[c.TalentLvlSkill()]
		hm = holdHitmark
		f = holdFrames
	}
	c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 6), hm, hm, c.particleCB)
	c.QueueCharTask(func() {
		if hold {
			c.gainHonor()
		} else {
			c.gainLove()
		}
		c.a1OnSkill()
		c.c2OnSkill()
		c.c6OnSkill()
	}, hm)
	c.SetCDWithDelay(action.ActionSkill, skillCD, hm)
	return action.Info{
		Frames:          frames.NewAbilFunc(f),
		AnimationLength: f[action.InvalidAction],
		CanQueueAfter:   f[action.ActionDash],
		State:           action.SkillState,
	}, nil
}

func (c *char) particleCB(a info.AttackCB) {
	if a.Target.Type() != info.TargettableEnemy || c.StatusIsActive(particleICDKey) {
		return
	}
	c.AddStatus(particleICDKey, 3*60, true)
	c.Core.QueueParticle(c.Base.Key.String(), particleCount, attributes.Cryo, c.ParticleDelay)
}

func (c *char) gainLove() {
	c.DeleteStatus(honorKey)
	c.DeleteStatus(honorBurstKey)
	c.bless = blessLove
	c.AddStatus(crownKey, crownDur, false)
	c.crownSrc = c.Core.F
	c.QueueCharTask(c.crownTick(c.crownSrc), crownInterval)
}

func (c *char) gainHonor() {
	c.DeleteStatus(crownKey)
	c.DeleteStatus(loveBurstKey)
	c.crownSrc = -1
	c.bless = blessHonor
	c.AddStatus(honorKey, honorDur, false)
	c.ResetNormalCounter()
}

// crownTick: the Palestar Crown follows the active character; 2 Cryo hits every 2s (the second one is Stellar
// Glimmer in Radiance). During To the New World it adds one Stellar-Conduct (Glimmer in Radiance) hit.
func (c *char) crownTick(src int) func() {
	return func() {
		if c.crownSrc != src || !c.StatusIsActive(crownKey) {
			return
		}
		tl := c.TalentLvlSkill()
		ai := info.AttackInfo{
			ActorIndex: c.Index(),
			Abil:       "Palestar Crown",
			AttackTag:  attacks.AttackTagElementalArt,
			ICDTag:     attacks.ICDTagElementalArt,
			ICDGroup:   attacks.ICDGroupDefault,
			StrikeType: attacks.StrikeTypeDefault,
			Element:    attributes.Cryo,
			Durability: 25,
			Mult:       crown[tl],
		}
		ap := combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 6)
		c.Core.QueueAttack(ai, ap, 0, 0)
		second := ai
		if g, ok := c.glimmer("Palestar Crown", crownSSC[tl], crownSSW[tl]); ok {
			second = g
		}
		c.Core.QueueAttack(second, ap, 0, crownGap)
		if c.StatusIsActive(loveBurstKey) {
			btl := c.TalentLvlBurst()
			c.Core.QueueAttack(c.sscOrGlimmer("Palestar Crown (New World)", burstCrownSSC[btl], burstCrownSSW[btl]), ap, 0, crownGap*2)
		}
		c.QueueCharTask(c.crownTick(src), crownInterval)
	}
}

// triumph: Palestar Edict: Triumph (after Anastasya's own Seal ends). mult: C6 version is 2.
func (c *char) triumph(mult float64) action.Info {
	c.DeleteStatus(triumphKey)
	tl := c.TalentLvlBurst()
	ai := c.sscOrGlimmer("Palestar Edict: Triumph", triumphSSC[tl]*mult, triumphSSW[tl]*mult)
	c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.PrimaryTarget(), nil, 7), triumphHitmark, triumphHitmark)
	return action.Info{
		Frames:          frames.NewAbilFunc(triumphFrames),
		AnimationLength: triumphFrames[action.InvalidAction],
		CanQueueAfter:   triumphFrames[action.ActionSwap],
		State:           action.SkillState,
	}
}

// doom: Palestar Edict: Doom (after the other members' Seal ends): 5 Cryo hits, then 3 Stellar-Conduct hits.
func (c *char) doom() action.Info {
	c.DeleteStatus(doomKey)
	tl := c.TalentLvlBurst()
	c2 := c.c2HonorMult()
	for i, hm := range doomHitmarks {
		var ai info.AttackInfo
		if i < 5 {
			ai = info.AttackInfo{
				ActorIndex: c.Index(),
				Abil:       "Palestar Edict: Doom",
				AttackTag:  attacks.AttackTagElementalArt,
				ICDTag:     attacks.ICDTagElementalArt,
				ICDGroup:   attacks.ICDGroupDefault,
				StrikeType: attacks.StrikeTypeDefault,
				Element:    attributes.Cryo,
				Durability: 25,
				Mult:       doomCryo[tl] * c2,
			}
		} else {
			j := i - 5
			ai = c.sscOrGlimmer("Palestar Edict: Doom", doomSSC[j][tl]*c2, doomSSW[j][tl]*c2)
		}
		c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.PrimaryTarget(), nil, 6), hm, hm)
	}
	return action.Info{
		Frames:          frames.NewAbilFunc(doomFrames),
		AnimationLength: doomFrames[action.InvalidAction],
		CanQueueAfter:   doomFrames[action.ActionSwap],
		State:           action.SkillState,
	}
}
