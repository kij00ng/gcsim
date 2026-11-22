package lohen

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
	skillCD        = 18 * 60
	masterStart    = 5
	interestDur    = 9 * 60
	interestExtend = 6 * 60
	interestICD    = 18 * 60
)

// ESTIMATES from xxAT6ZHhd-U: Unforeseen Strike -> N1 is ~12f; Etched Into Bone and Soul hits
// ~36/42/55/60f after the cast and N1 can follow ~66f after the cast.
var (
	skillFrames   []int
	raidFrames    []int
	raidHitmarks  = []int{36, 42, 55, 60}
	raidHitRadius = 2.0
)

func init() {
	skillFrames = frames.InitAbilSlice(30)
	skillFrames[action.ActionAttack] = 12
	skillFrames[action.ActionCharge] = 12
	skillFrames[action.ActionBurst] = 14
	skillFrames[action.ActionDash] = 12
	skillFrames[action.ActionJump] = 12
	skillFrames[action.ActionSwap] = 18

	raidFrames = frames.InitAbilSlice(75)
	raidFrames[action.ActionAttack] = 66
	raidFrames[action.ActionCharge] = 66
	raidFrames[action.ActionBurst] = 66
	raidFrames[action.ActionDash] = 62
	raidFrames[action.ActionJump] = 62
	raidFrames[action.ActionSwap] = 64
}

func (c *char) Skill(p map[string]int) (action.Info, error) {
	if c.inMasterstroke() {
		return c.raid()
	}

	c.QueueCharTask(c.enterMasterstroke, masterStart)
	c.SetCDWithDelay(action.ActionSkill, skillCD, masterStart)

	return action.Info{
		Frames:          frames.NewAbilFunc(skillFrames),
		AnimationLength: skillFrames[action.InvalidAction],
		CanQueueAfter:   skillFrames[action.ActionAttack],
		State:           action.SkillState,
	}, nil
}

func (c *char) enterMasterstroke() {
	c.AddStatus(masterKey, masterDur, false)
	c.joy = 0
	c.raidCount = 0
	c.raidMax = 3
	if c.Base.Cons >= 6 {
		c.raidMax += 2
	}
	c.interestOnSkill()
	c.c4OnEnter()
	c.Core.Log.NewEvent("enter masterstroke", glog.LogCharacterEvent, c.Index()).
		Write("will", c.will)
}

// interestOnSkill: "Joy of Interest" passive, +1 Unforeseen Strike level for 9s (+6s when another party
// member's NA/Skill/Burst level is at least Lohen's skill level). 18s ICD.
func (c *char) interestOnSkill() {
	if c.StatusIsActive(interestICDKey) {
		return
	}
	c.AddStatus(interestICDKey, interestICD, false)
	dur := interestDur
	lvl := c.TalentLvlSkill()
	for _, x := range c.Core.Player.Chars() {
		if x.Index() == c.Index() {
			continue
		}
		if x.TalentLvlAttack() >= lvl || x.TalentLvlSkill() >= lvl || x.TalentLvlBurst() >= lvl {
			dur += interestExtend
			break
		}
	}
	c.AddStatus(interestKey, dur, false)
}

func (c *char) raid() (action.Info, error) {
	c.raidCount++
	c.joy = 0

	var willUsed float64
	hit := false
	for i, hm := range raidHitmarks {
		first := i == 0
		c.QueueCharTask(func() {
			if first {
				willUsed = c.will
				if c.Base.Cons < 6 {
					c.will = 0
				}
				c.Core.Log.NewEvent("etched into bone and soul", glog.LogCharacterEvent, c.Index()).
					Write("will_used", willUsed).
					Write("count", c.raidCount)
			}
			ai := info.AttackInfo{
				ActorIndex: c.Index(),
				Abil:       "Etched Into Bone and Soul",
				AttackTag:  attacks.AttackTagElementalArt,
				ICDTag:     attacks.ICDTagLohenRaid,
				ICDGroup:   attacks.ICDGroupDefault,
				StrikeType: attacks.StrikeTypeSpear,
				Element:    attributes.Cryo,
				Durability: 25,
				Mult:       raid[c.skillLvl()] * willBonus(willUsed, raidWill),
			}
			snap := c.Snapshot(&ai)
			if c.Base.Cons >= 6 {
				snap.Stats[attributes.CD] += 1.75
			}
			cb := func(a info.AttackCB) {
				if hit || a.Target.Type() != info.TargettableEnemy {
					return
				}
				hit = true
				c.onRaidHit(willUsed)
			}
			c.Core.QueueAttackWithSnap(ai, snap,
				combat.NewCircleHitOnTarget(c.Core.Combat.PrimaryTarget(), nil, raidHitRadius), 0, cb)
		}, hm)
	}

	return action.Info{
		Frames:          frames.NewAbilFunc(raidFrames),
		AnimationLength: raidFrames[action.InvalidAction],
		CanQueueAfter:   raidFrames[action.ActionDash],
		State:           action.SkillState,
	}, nil
}

// onRaidHit runs once per Etched Into Bone and Soul cast, on its first hit.
func (c *char) onRaidHit(willUsed float64) {
	c.hexereiOnSpend(willUsed)
	c.c2OnSpend()
	c.c6OnSpend(true)
}
