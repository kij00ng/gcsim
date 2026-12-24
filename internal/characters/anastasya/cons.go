package anastasya

import (
	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	c2LoveKey     = "anastasya-c2-love"
	c2HonorKey    = "anastasya-c2-honor"
	c6LoveKey     = "anastasya-c6-love"  // Elevation
	c6HonorKey    = "anastasya-c6-honor" // Elevation
	c6LoveSwapKey = "anastasya-c6-love-swap"
	c6HonorTapKey = "anastasya-c6-honor-tap"
	c6ICDKey      = "anastasya-c6-icd"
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

// c6OnSkill (30s, once per 15s). Love: the next swap-in of another member triggers Triumph at 200%, party Stellar
// Glimmer DMG Elevated by 10%. Honor: the next tapped E triggers Doom's third attack at 250% (lost when the members'
// Seal ends), counting the Accolades of every member, and Anastasya's Stellar Glimmer DMG is Elevated by 20%.
func (c *char) c6OnSkill() {
	if c.Base.Cons < 6 || c.StatusIsActive(c6ICDKey) {
		return
	}
	c.AddStatus(c6ICDKey, 15*60, false)
	for _, k := range []string{c6LoveKey, c6LoveSwapKey, c6HonorKey, c6HonorTapKey} {
		c.DeleteStatus(k)
	}
	if c.bless == blessLove {
		c.AddStatus(c6LoveKey, 30*60, false)
		c.AddStatus(c6LoveSwapKey, 30*60, false)
	} else {
		c.AddStatus(c6HonorKey, 30*60, false)
		c.AddStatus(c6HonorTapKey, 30*60, false)
	}
}

func (c *char) c6OnSwapIn() {
	if !c.StatusIsActive(c6LoveSwapKey) {
		return
	}
	c.DeleteStatus(c6LoveSwapKey)
	c.queueTriumph("Palestar Edict: Triumph (C6)", 2)
}

func (c *char) c6HonorTap() action.Info {
	c.DeleteStatus(c6HonorTapKey)
	n := maxDooms - 1
	c.QueueCharTask(func() {
		tl := c.TalentLvlBurst()
		mult := 2.5 * c.c2HonorMult()
		ai := c.sscOrGlimmer("Palestar Edict: Doom 3 (C6)", doomSSC[n][tl]*mult, doomSSW[n][tl]*mult)
		c.c6AllUnits = true // the hit snapshots here
		c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 7), 0, 0)
		c.c6AllUnits = false
	}, doomHitmarks[n])
	return action.Info{
		Frames:          frames.NewAbilFunc(doomFrames[n]),
		AnimationLength: doomFrames[n][action.InvalidAction],
		CanQueueAfter:   doomFrames[n][action.ActionSkill],
		State:           action.SkillState,
	}
}
