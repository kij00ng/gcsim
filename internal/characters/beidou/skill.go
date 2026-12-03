package beidou

import (
	"fmt"

	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/shield"
	"github.com/genshinsim/gcsim/pkg/reactable"
)

var (
	skillFrames       []int
	skillHitlagStages = []float64{.09, .09, .15}
	skillRadius       = []float64{6, 7, 8}
)

const (
	skillHitmark   = 23
	particleICDKey = "beidou-particle-icd"
)

func init() {
	skillFrames = frames.InitAbilSlice(45)
	skillFrames[action.ActionAttack] = 44
	skillFrames[action.ActionDash] = 24
	skillFrames[action.ActionJump] = 24
	skillFrames[action.ActionSwap] = 44
}

func (c *char) Skill(p map[string]int) (action.Info, error) {
	// 0 for base dmg, 1 for 1x bonus, 2 for max bonus
	counter := p["counter"]
	// Polaris (Witch's Revelation): holding the skill gains 1 stack of power every 0.8s even when not hit.
	// hold=N holds for N stacks (max 2); the release is delayed by 0.8s per stack.
	hold := 0
	if c.revelation && p["hold"] > 0 {
		hold = min(p["hold"], 2)
		counter = max(counter, hold)
	}
	extra := hold * polarisStackFrames
	if counter >= 2 {
		counter = 2
		c.a4()
	}

	ai := info.AttackInfo{
		ActorIndex:         c.Index(),
		Abil:               "Tidecaller",
		AttackTag:          attacks.AttackTagElementalArt,
		ICDTag:             attacks.ICDTagNone,
		ICDGroup:           attacks.ICDGroupDefault,
		StrikeType:         attacks.StrikeTypeBlunt,
		PoiseDMG:           float64(100 * (counter + 1)),
		Element:            attributes.Electro,
		Durability:         50,
		Mult:               skillbase[c.TalentLvlSkill()] + skillbonus[c.TalentLvlSkill()]*float64(counter),
		HitlagFactor:       0.01,
		HitlagHaltFrames:   skillHitlagStages[counter] * 60,
		CanBeDefenseHalted: true,
	}
	if counter > 0 {
		ai.Abil += fmt.Sprintf(" (Level %v)", counter)
	}
	c.Core.QueueAttack(
		ai,
		combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, skillRadius[counter]),
		skillHitmark+extra,
		skillHitmark+extra,
		c.makeParticleCB(counter),
		c.polarisCB(hold),
	)

	// add shield
	c.Core.Player.Shields.Add(&shield.Tmpl{
		ActorIndex: c.Index(),
		Target:     c.Index(),
		Src:        c.Core.F,
		ShieldType: shield.BeidouThunderShield,
		Name:       "Tidecaller (Shield)",
		HP:         shieldPer[c.TalentLvlSkill()]*c.MaxHP() + shieldBase[c.TalentLvlSkill()],
		Ele:        attributes.Electro,
		Expires:    c.Core.F + skillHitmark + extra, // last until hitmark
	})

	c.SetCDWithDelay(action.ActionSkill, 450, 4+extra)

	return action.Info{
		Frames:          func(next action.Action) int { return skillFrames[next] + extra },
		AnimationLength: skillFrames[action.InvalidAction] + extra,
		CanQueueAfter:   skillFrames[action.ActionDash] + extra, // earliest cancel
		State:           action.SkillState,
	}, nil
}

const (
	polarisStackFrames = 48 // 0.8s
	polarisICDKey      = "beidou-polaris-icd"
)

// polarisCB: a held Tidecaller that hits reduces its CD by 4s and restores 8 Energy per stack of power,
// once every 15s (Witch's Revelation: Polaris).
func (c *char) polarisCB(stacks int) info.AttackCBFunc {
	if stacks <= 0 {
		return nil
	}
	done := false
	return func(a info.AttackCB) {
		if done || a.Target.Type() != info.TargettableEnemy || c.StatusIsActive(polarisICDKey) {
			return
		}
		done = true
		c.AddStatus(polarisICDKey, 15*60, true)
		c.ReduceActionCooldown(action.ActionSkill, 4*60*stacks)
		c.AddEnergy("beidou-polaris", 8*float64(stacks))
	}
}

// isRadianceSSC: Witch's Revelation: inside a Polestar Field Beidou enters Radiance: Stellar-Conduct.
func (c *char) isRadianceSSC() bool {
	return c.revelation && c.StatusIsActive(reactable.PolestarFieldKey)
}

func (c *char) makeParticleCB(counter int) info.AttackCBFunc {
	return func(a info.AttackCB) {
		if a.Target.Type() != info.TargettableEnemy {
			return
		}
		if c.StatusIsActive(particleICDKey) {
			return
		}
		c.AddStatus(particleICDKey, 0.4*60, true)

		// 2 if no hit, 3 if 1 hit, 4 if perfect
		c.Core.QueueParticle(c.Base.Key.String(), 2+float64(counter), attributes.Electro, c.ParticleDelay)
	}
}
