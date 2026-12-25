package anastasya

import (
	"fmt"

	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

const (
	tapHitmark     = 17
	tapCDStart     = 14
	holdHitmark    = 45 // the Blessing and the CD start at holdStart
	holdStart      = 15
	skillCD        = 15 * 60
	crownDur       = 20 * 60
	honorDur       = 15 * 60
	crownFirst     = 156 // first hit, from the cast
	crownLead      = 62  // an attack needs a Crown only this long before it lands (footage: 37 to 69)
	crownInterval  = 119
	crownIntervalQ = 121 // during To the New World
	crownGap       = 6   // second hit of a Crown attack
	crownBurstGap  = 20  // hit added by To the New World
	particleCount  = 5
	particleICDKey = "anastasya-particle-icd"
	triumphHitmark = 28
	maxDooms       = 3
)

var (
	tapFrames     []int
	holdFrames    []int
	triumphFrames []int
	doomFrames    [maxDooms][]int
	doomCryoHits  = []int{5, 10, 15, 25, 30} // first Doom only
	doomHitmarks  = [maxDooms]int{35, 24, 74}
)

// Cancels and particle count are from 60 fps videos (7 players, and two recordings made for this file). A late press only
// makes a gap longer, so each value is the shortest one seen. Two signs on the HUD: the skill icon unlocks, and the other
// members' names in the party list light up when swapping is allowed again.
//   - Tap: 35f from the press to the party list (once with both ends visible, eight more fit: 22-23f after the cooldown
//     number, which shows 13-14f after the press). KQM's kqmsim (AGPLv3) also uses 35f for everything. The quickest real
//     Burst was 37f, the others 40-43f.
//   - Doom: skill icon and party list open together, first 38f, second 44f. N1 follows the first at 39f, the second at 42f.
//   - Hold: Burst and swap 50f (four and three times), N1 53f.
//
// The third Doom is from a single cast.
func init() {
	tapFrames = frames.InitAbilSlice(35)
	holdFrames = frames.InitAbilSlice(53)
	holdFrames[action.ActionBurst] = 50
	holdFrames[action.ActionSwap] = 50
	triumphFrames = frames.InitAbilSlice(25)
	doomFrames[0] = frames.InitAbilSlice(38)
	doomFrames[0][action.ActionAttack] = 39
	doomFrames[1] = frames.InitAbilSlice(44)
	doomFrames[1][action.ActionAttack] = 42
	doomFrames[2] = frames.InitAbilSlice(100)
}

func (c *char) Skill(p map[string]int) (action.Info, error) {
	if p["hold"] == 0 && c.honor() {
		if c.StatusIsActive(c6HonorTapKey) {
			return c.c6HonorTap(), nil
		}
		if c.doomsReady > 0 {
			return c.doom(), nil
		}
		return c.skillEndHonor(), nil
	}
	if p["hold"] != 0 {
		return c.skillHold(), nil
	}
	return c.skillTap(), nil
}

// skillEndHonor: without a Doom, E only ends the Blessing of Honor and the Seal, also while it is on cooldown: no DMG,
// and the cooldown keeps running (footage: five of five presses). A new E takes another press. How soon the next action
// can follow is not known.
func (c *char) skillEndHonor() action.Info {
	c.endHonor()
	return action.Info{
		Frames:          func(action.Action) int { return 1 },
		AnimationLength: 1,
		CanQueueAfter:   1,
		State:           action.SkillState,
	}
}

func (c *char) skillTap() action.Info {
	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       "Polestar's Divine Judgment (Tap)",
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagNone,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Cryo,
		Durability: 25,
		Mult:       skillTap[c.TalentLvlSkill()],
	}
	c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 6), tapHitmark, tapHitmark, c.particleCB)
	c.gainLove()
	c.onBlessing()
	c.SetCDWithDelay(action.ActionSkill, skillCD, tapCDStart)
	return action.Info{
		Frames:          frames.NewAbilFunc(tapFrames),
		AnimationLength: tapFrames[action.InvalidAction],
		CanQueueAfter:   tapFrames[action.ActionDash],
		State:           action.SkillState,
	}
}

// skillHold: the press ends a running Blessing of Honor, as in skillEndHonor. The footage does not show whether holding
// on then casts a new Hold E; here it does, for scripts that press E twice in the game.
func (c *char) skillHold() action.Info {
	c.endHonor()
	c.QueueCharTask(func() {
		c.gainHonor()
		c.onBlessing()
		c.SetCD(action.ActionSkill, skillCD)
	}, holdStart)
	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       "Polestar's Divine Judgment (Hold)",
		AttackTag:  attacks.AttackTagElementalArtHold,
		ICDTag:     attacks.ICDTagNone,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Cryo,
		Durability: 25,
		Mult:       skillHold[c.TalentLvlSkill()],
	}
	c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 6), holdHitmark, holdHitmark, c.particleCB)
	return action.Info{
		Frames:          frames.NewAbilFunc(holdFrames),
		AnimationLength: holdFrames[action.InvalidAction],
		CanQueueAfter:   holdFrames[action.ActionBurst],
		State:           action.SkillState,
	}
}

func (c *char) onBlessing() {
	c.a1OnSkill()
	c.c2OnSkill()
	c.c6OnSkill()
}

func (c *char) particleCB(a info.AttackCB) {
	if a.Target.Type() != info.TargettableEnemy || c.StatusIsActive(particleICDKey) {
		return
	}
	c.AddStatus(particleICDKey, 15*60, true)
	c.Core.QueueParticle(c.Base.Key.String(), particleCount, attributes.Cryo, c.ParticleDelay)
}

func (c *char) gainLove() {
	c.endHonor()
	c.bless = blessLove
	dur := crownDur
	if c.StatusIsActive(loveBurstKey) {
		dur += c.StatusExpiry(loveBurstKey) - c.Core.F // the timer stays paused until To the New World ends
	}
	c.AddStatus(crownKey, dur, false)
	c.crownSrc = c.Core.F
	c.Core.Tasks.Add(c.crownTick(c.crownSrc), crownFirst-crownLead)
}

func (c *char) gainHonor() {
	c.DeleteStatus(crownKey)
	c.DeleteStatus(loveBurstKey)
	c.crownSrc = -1
	c.bless = blessHonor
	c.AddStatus(honorKey, honorDur, false)
	c.ResetNormalCounter()
}

func (c *char) endHonor() {
	if c.bless == blessHonor {
		c.bless = blessNone
	}
	c.DeleteStatus(honorKey)
	c.DeleteStatus(honorBurstKey)
	c.endHonorSeal()
	c.doomsReady = 0
	c.doomStage = 0
}

// crownTick starts an attack of the Palestar Crown, which follows the active character, every 2s.
func (c *char) crownTick(src int) func() {
	return func() {
		if c.crownSrc != src || !c.StatusIsActive(crownKey) {
			return
		}
		newWorld := c.StatusIsActive(loveBurstKey)
		c.Core.Tasks.Add(func() { c.crownAttack(newWorld) }, crownLead)
		next := crownInterval
		if newWorld {
			next = crownIntervalQ
		}
		c.Core.Tasks.Add(c.crownTick(src), next)
	}
}

// crownAttack: 2 Cryo hits (the second one is Stellar Glimmer in Radiance). To the New World adds one Stellar-Conduct
// (Glimmer in Radiance) hit.
func (c *char) crownAttack(newWorld bool) {
	tl := c.TalentLvlSkill()
	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       "Palestar Crown",
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagElementalArt,
		ICDGroup:   attacks.ICDGroupAnastasyaSkill,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Cryo,
		Durability: 25,
		Mult:       crown[tl],
	}
	ap := combat.NewCircleHitOnTarget(c.Core.Combat.PrimaryTarget(), nil, 6)
	c.Core.QueueAttack(ai, ap, 0, 0)
	second := ai
	if g, ok := c.glimmer("Palestar Crown", crownSSC[tl], crownSSW[tl]); ok {
		second = g
	}
	c.Core.QueueAttack(second, ap, crownGap, crownGap)
	if newWorld {
		btl := c.TalentLvlBurst()
		c.Core.QueueAttack(c.sscOrGlimmer("Palestar Crown (New World)", burstCrownSSC[btl], burstCrownSSW[btl]), ap, crownBurstGap, crownBurstGap)
	}
}

func (c *char) queueTriumph(abil string, mult float64) {
	tl := c.TalentLvlBurst()
	ai := c.sscOrGlimmer(abil, triumphSSC[tl]*mult, triumphSSW[tl]*mult)
	c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.PrimaryTarget(), nil, 5), triumphHitmark, triumphHitmark)
}

// doom: Palestar Edict: Doom, one per unsealed member. 1st: 5 Cryo hits and a Stellar-Conduct hit, 2nd and 3rd: one
// stronger Stellar-Conduct hit each (the 3rd has a long animation).
func (c *char) doom() action.Info {
	n := min(c.doomStage, maxDooms-1)
	c.doomStage++
	c.doomsReady--
	tl := c.TalentLvlBurst()
	c2 := c.c2HonorMult()
	ap := combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 7)
	if n == 0 {
		ai := info.AttackInfo{
			ActorIndex: c.Index(),
			Abil:       "Palestar Edict: Doom 1",
			AttackTag:  attacks.AttackTagElementalArt,
			ICDTag:     attacks.ICDTagElementalArt,
			ICDGroup:   attacks.ICDGroupDefault,
			StrikeType: attacks.StrikeTypeDefault,
			Element:    attributes.Cryo,
			Durability: 25,
			Mult:       doomCryo[tl] * c2,
		}
		for _, hm := range doomCryoHits {
			c.Core.QueueAttack(ai, ap, hm, hm)
		}
	}
	ai := c.sscOrGlimmer(fmt.Sprintf("Palestar Edict: Doom %v", n+1), doomSSC[n][tl]*c2, doomSSW[n][tl]*c2)
	c.Core.QueueAttack(ai, ap, doomHitmarks[n], doomHitmarks[n])
	return action.Info{
		Frames:          frames.NewAbilFunc(doomFrames[n]),
		AnimationLength: doomFrames[n][action.InvalidAction],
		CanQueueAfter:   min(doomFrames[n][action.ActionSkill], doomFrames[n][action.ActionAttack]),
		State:           action.SkillState,
	}
}
