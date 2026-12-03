package valeriy

import (
	"slices"

	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/core/player/shield"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	skillCD            = 10 * 60
	skillHitmark       = 25 // measured 2026-11-29: hit number 24-26f after the press (3 tries)
	skillMomentumDelay = 24
	shieldDur          = 18 * 60
	particleICDKey     = "valeriy-particle-icd"
	particleICDTime    = 6 * 60
	particleCount      = 2 // measured 2026-11-29: burst gauge rise after one skill, 3 tries, ER 100%
	c2Key              = "valeriy-c2"
)

// Measured: the mortar stance can start ~32f after the skill.
var skillFrames []int

func init() {
	skillFrames = frames.InitAbilSlice(45) // animation runs at least to the measured E -> dash (45f)
	skillFrames[action.ActionAttack] = 34
	skillFrames[action.ActionCharge] = 32
	skillFrames[action.ActionBurst] = 34
	skillFrames[action.ActionDash] = 45 // 2026-11-29: E -> dash 44-45f (3 tries)
	skillFrames[action.ActionJump] = 45
	skillFrames[action.ActionSwap] = 36 // 2026-11-29: E -> swap 34-40f (3 tries)
}

func (c *char) Skill(p map[string]int) (action.Info, error) {
	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       "Active Defense: Bastion Charge",
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagElementalArt,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeBlunt,
		Element:    attributes.Electro,
		Durability: 25,
		Mult:       skill[c.TalentLvlSkill()],
	}
	c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.Player(), info.Point{Y: 1.5}, 3.5), skillHitmark, skillHitmark, c.particleCB)

	// Momentum and the shield arrive a few frames before the dash hit so a mortar queued at the earliest
	// cancel (32f) already sees them.
	c.QueueCharTask(func() {
		gain := momentumSkill
		if c.Base.Cons >= 1 && !c.usedFirstE {
			gain *= 2.5
		}
		c.usedFirstE = true
		c.addMomentum("bastion-charge", gain)
		tl := c.TalentLvlSkill()
		c.Core.Player.Shields.Add(&shield.Tmpl{
			ActorIndex: c.Index(),
			Target:     -1,
			Src:        c.Core.F,
			ShieldType: shield.ValeriySkill,
			Name:       "Supercharged Shield",
			HP:         shieldPct[tl]*c.TotalAtk() + shieldFlat[tl],
			Ele:        attributes.Electro,
			Expires:    c.Core.F + shieldDur,
		})
		c.c2OnSkill()
	}, skillMomentumDelay)
	c.SetCDWithDelay(action.ActionSkill, skillCD, 2)

	return action.Info{
		Frames:          frames.NewAbilFunc(skillFrames),
		AnimationLength: skillFrames[action.InvalidAction],
		CanQueueAfter:   slices.Min(skillFrames), // earliest cancel (E -> mortar is 32f)
		State:           action.SkillState,
	}, nil
}

func (c *char) particleCB(a info.AttackCB) {
	if a.Target.Type() != info.TargettableEnemy || c.StatusIsActive(particleICDKey) {
		return
	}
	c.AddStatus(particleICDKey, particleICDTime, false)
	c.Core.QueueParticle(c.Base.Key.String(), particleCount, attributes.Electro, c.ParticleDelay)
}

// C2: party EM +100 for 18s after the skill.
func (c *char) c2OnSkill() {
	if c.Base.Cons < 2 {
		return
	}
	m := make([]float64, attributes.EndStatType)
	m[attributes.EM] = 100
	for _, x := range c.Core.Player.Chars() {
		x.AddStatMod(character.StatMod{
			Base:         modifier.NewBaseWithHitlag(c2Key, 18*60),
			AffectedStat: attributes.EM,
			Amount:       func() []float64 { return m },
		})
	}
}
