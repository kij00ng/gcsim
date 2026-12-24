package anastasya

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	c2LoveKey  = "anastasya-c2-love"
	c2HonorKey = "anastasya-c2-honor"
	c6LoveKey  = "anastasya-c6-love"
	c6HonorKey = "anastasya-c6-honor"
	c6ICDKey   = "anastasya-c6-icd"
)

func (c *char) c2OnSkill() {
	if c.Base.Cons < 2 {
		return
	}
	if c.bless == blessLove {
		c.AddStatus(c2LoveKey, 30*60, false)
	} else {
		c.AddStatus(c2HonorKey, 15*60, false)
	}
}

// c2HonorMult: Honor: Normal Attacks, The Evernight Yields to Dawn and Doom deal 130% DMG for 15s.
func (c *char) c2HonorMult() float64 {
	if c.StatusIsActive(c2HonorKey) {
		return 1.3
	}
	return 1
}

// c2Init: Love: party Stellar Glimmer CRIT DMG +50% for 30s. Always: party Stellar Glimmer DMG Elevated by 5%.
// c6 Elevation (+10% party for Love, +20% Anastasya for Honor) is added here too.
func (c *char) c2Init() {
	if c.Base.Cons < 2 {
		return
	}
	elev := func(ai *info.AttackInfo) {
		e := 0.05
		if c.StatusIsActive(c6LoveKey) {
			e += 0.1
		}
		if c.StatusIsActive(c6HonorKey) && ai.ActorIndex == c.Index() {
			e += 0.2
		}
		ai.Elevation += e
	}
	c.Core.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		atk := args[1].(*info.AttackEvent)
		if !atk.Info.AttackTag.IsStellarDirect() {
			return
		}
		elev(&atk.Info)
	}, "anastasya-c2-elev")
	c.Core.Events.Subscribe(event.OnSpecialReactionContrib, func(args ...any) {
		atk := args[1].(*info.AttackEvent)
		if atk.Info.AttackTag != attacks.AttackTagReactionStellarSwirl {
			return
		}
		elev(&atk.Info)
		if c.StatusIsActive(c2LoveKey) {
			atk.Snapshot.Stats[attributes.CD] += 0.5
		}
	}, "anastasya-c2-react")
	for _, x := range c.Core.Player.Chars() {
		m := make([]float64, attributes.EndStatType)
		m[attributes.CD] = 0.5
		x.AddAttackMod(character.AttackMod{
			Base: modifier.NewBase("anastasya-c2-cd", -1),
			Amount: func(atk *info.AttackEvent, _ info.Target) []float64 {
				if !c.StatusIsActive(c2LoveKey) || !atk.Info.AttackTag.IsStellarDirect() {
					return nil
				}
				return m
			},
		})
	}
}

// c6OnSkill: Love: the next swap-in of another member triggers Triumph at 200%. Honor: the next tapped E
// triggers Doom's third hit at 250% (the "considered to have every Accolade" part is not modeled). 30s, 15s CD.
func (c *char) c6OnSkill() {
	if c.Base.Cons < 6 || c.StatusIsActive(c6ICDKey) {
		return
	}
	c.AddStatus(c6ICDKey, 15*60, false)
	if c.bless == blessLove {
		c.AddStatus(c6LoveKey, 30*60, false)
	} else {
		c.AddStatus(c6HonorKey, 30*60, false)
	}
}

func (c *char) c6Init() {}

func (c *char) c6OnSwapIn() {
	if !c.StatusIsActive(c6LoveKey) {
		return
	}
	c.DeleteStatus(c6LoveKey)
	tl := c.TalentLvlBurst()
	ai := c.sscOrGlimmer("Palestar Edict: Triumph (C6)", triumphSSC[tl]*2, triumphSSW[tl]*2)
	c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.PrimaryTarget(), nil, 7), 0, triumphHitmark)
}

func (c *char) c6HonorTap() bool {
	if !c.StatusIsActive(c6HonorKey) || !c.honor() {
		return false
	}
	c.DeleteStatus(c6HonorKey)
	tl := c.TalentLvlBurst()
	ai := c.sscOrGlimmer("Palestar Edict: Doom (C6)", doomSSC[2][tl]*2.5, doomSSW[2][tl]*2.5)
	c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.PrimaryTarget(), nil, 6), tapHitmark, tapHitmark)
	return true
}

func (c *char) c6OnSealEnd() { c.DeleteStatus(c6HonorKey) }
