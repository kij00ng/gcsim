package vesna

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
	skillHitmark    = 20
	armedStart      = 18
	particleICDKey  = "vesna-particle-icd"
	particleICDTime = 10 * 60
	particleCount   = 4 // ESTIMATE
)

// ESTIMATES.
var (
	skillFrames  []int
	swordFrames  [3][]int
	swordHitmark = [3]int{14, 16, 30}
)

func init() {
	// The Art of Victory -> Windborne Sword Lv1: measured 37f (YouTube fgOjt-_BLPw, 60fps, 2 tries).
	skillFrames = frames.InitAbilSlice(44)
	skillFrames[action.ActionAttack] = 37
	skillFrames[action.ActionCharge] = 37
	skillFrames[action.ActionSkill] = 37
	skillFrames[action.ActionBurst] = 39
	skillFrames[action.ActionDash] = 33
	skillFrames[action.ActionJump] = 33
	skillFrames[action.ActionSwap] = 37

	// Windborne Sword -> next action, measured (YouTube fgOjt-_BLPw, 60fps, sword cast = essence pip drop):
	// Lv1 -> Lv2 32f (2 tries); Lv2 -> Charged/Burst 68-74f (2 tries); Lv3 -> Charged 80-90f (3 tries).
	// Dash/jump/swap: estimates.
	for i, l := range []int{32, 68, 84} {
		swordFrames[i] = frames.InitAbilSlice(l + 6)
		swordFrames[i][action.ActionAttack] = l
		swordFrames[i][action.ActionCharge] = l
		swordFrames[i][action.ActionSkill] = l
		swordFrames[i][action.ActionBurst] = l
		swordFrames[i][action.ActionDash] = l - 8
		swordFrames[i][action.ActionJump] = l - 8
		swordFrames[i][action.ActionSwap] = l - 2
	}
}

func (c *char) Skill(p map[string]int) (action.Info, error) {
	if c.armed() {
		return c.windborneSword()
	}

	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       "The Art of Victory",
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagElementalArt,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Anemo,
		Durability: 25,
		Mult:       skill[c.TalentLvlSkill()],
	}
	c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 5), skillHitmark, skillHitmark,
		c.particleCB)

	c.disc = c.disc[:0] // using The Art of Victory clears Disciplinary Action
	c.QueueCharTask(c.enterArmed, armedStart)
	c.SetCDWithDelay(action.ActionSkill, skillCD, armedStart)

	return action.Info{
		Frames:          frames.NewAbilFunc(skillFrames),
		AnimationLength: skillFrames[action.InvalidAction],
		CanQueueAfter:   skillFrames[action.ActionDash],
		State:           action.SkillState,
	}, nil
}

func (c *char) enterArmed() {
	src := c.Core.F
	c.armedSrc = src
	c.AddStatus(armedKey, armedDur, false)
	c.swordUses = 0
	c.lv3Uses = 0
	c.lv3Max = 3
	c.c1Free = false
	if c.Base.Cons >= 1 {
		c.lv3Max = 4
		c.c1Free = true
	}
	c.addEssence("art-of-victory", essenceSkill)
	c.c2OnArmed()
	c.Core.Tasks.Add(func() { c.exitArmed(src) }, armedDur)
	c.Core.Log.NewEvent("vesna enters armed for action", glog.LogCharacterEvent, c.Index())
}

func (c *char) windborneSword() (action.Info, error) {
	lvl := min(c.swordUses, 2) // 0: Lv1, 1: Lv2, 2: Lv3
	c.swordUses++
	if lvl == 2 && c.c1Free {
		c.c1Free = false
	} else {
		c.addEssence("windborne-sword", -essenceCost)
	}
	c.addDisc(1)

	tl := c.TalentLvlSkill()
	switch lvl {
	case 0, 1:
		mult := swordLv1[tl]
		abil := "Windborne Sword Lv1"
		if lvl == 1 {
			mult = swordLv2[tl]
			abil = "Windborne Sword Lv2"
		}
		ai := info.AttackInfo{
			ActorIndex: c.Index(),
			Abil:       abil,
			AttackTag:  attacks.AttackTagElementalArt,
			ICDTag:     attacks.ICDTagVesnaSword,
			ICDGroup:   attacks.ICDGroupDefault,
			StrikeType: attacks.StrikeTypeSlash,
			Element:    attributes.Anemo,
			Durability: 25,
			Mult:       mult,
		}
		c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 5), swordHitmark[lvl], swordHitmark[lvl],
			c.particleCB)
		if lvl == 1 {
			c.blade("Windborne Sword Lv2 Spirit Blade", bladeLv2[tl], bladeLv2SSw[tl], attacks.AttackTagElementalArt, 5, swordHitmark[lvl]+20)
		}
	default:
		c.lv3Uses++
		for i := 0; i < 4; i++ {
			c.blade("Windborne Sword Lv3 Spirit Blade", bladeLv3[tl], bladeLv3SSw[tl], attacks.AttackTagElementalArt, 5, swordHitmark[2]+8*i)
		}
		c.blade("Windborne Sword Lv3 Final Hit", bladeLv3Final[tl], bladeLv3FinalSSw[tl], attacks.AttackTagElementalArt, 5, swordHitmark[2]+42)
		c.c6OnLv3()
		if c.lv3Uses >= c.lv3Max {
			src := c.armedSrc
			c.QueueCharTask(func() { c.exitArmed(src) }, swordHitmark[2]+42)
		}
	}

	return action.Info{
		Frames:          frames.NewAbilFunc(swordFrames[lvl]),
		AnimationLength: swordFrames[lvl][action.InvalidAction],
		CanQueueAfter:   swordFrames[lvl][action.ActionDash],
		State:           action.SkillState,
	}, nil
}

// particleCB: ESTIMATE of 4 particles once per skill cycle (the datamine drops a ball on the first
// skill-type hit and re-arms it when The Art of Victory is used).
func (c *char) particleCB(a info.AttackCB) {
	if a.Target.Type() != info.TargettableEnemy || c.StatusIsActive(particleICDKey) {
		return
	}
	c.AddStatus(particleICDKey, particleICDTime, false)
	c.Core.QueueParticle(c.Base.Key.String(), particleCount, attributes.Anemo, c.ParticleDelay)
}
