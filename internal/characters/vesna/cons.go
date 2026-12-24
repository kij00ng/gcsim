package vesna

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"

	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
)

const (
	c6Key        = "vesna-c6-transpose"
	c6Dur        = 5 * 60
	c6Hitmark    = 16
	transposeLen = 36 // ESTIMATE
)

var transposeFrames []int

func init() {
	transposeFrames = frames.InitAbilSlice(transposeLen + 6)
	transposeFrames[action.ActionAttack] = transposeLen
	transposeFrames[action.ActionSkill] = transposeLen
	transposeFrames[action.ActionBurst] = transposeLen
	transposeFrames[action.ActionDash] = transposeLen - 10
	transposeFrames[action.ActionSwap] = transposeLen - 4
}

// C1: Lv3 cap 4 and first Lv3 free (skill.go); Stellar Swirl DMG +20% while Armed for Action.
func (c *char) c1Init() {
	if c.Base.Cons < 1 {
		return
	}
	c.AddReactBonusMod(character.ReactBonusMod{
		Base: modifier.NewBase("vesna-c1", -1),
		Amount: func(ai info.AttackInfo) float64 {
			if !c.armed() {
				return 0
			}
			switch ai.AttackTag {
			case attacks.AttackTagDirectStellarSwirl, attacks.AttackTagReactionStellarSwirl:
				return 0.2
			}
			return 0
		},
	})
}

// C2: entering Armed for Action grants max Disciplinary Action; ATK +40% while at max stacks.
func (c *char) c2Init() {
	if c.Base.Cons < 2 {
		return
	}
	c.c2Buff = newStats()
	c.c2Buff[attributes.ATKP] = 0.4
	c.AddStatMod(character.StatMod{
		Base:         modifier.NewBase("vesna-c2", -1),
		AffectedStat: attributes.ATKP,
		Amount: func() []float64 {
			if c.discStacks() < discMax {
				return nil
			}
			return c.c2Buff
		},
	})
}

func (c *char) c2OnArmed() {
	if c.Base.Cons < 2 {
		return
	}
	c.addDisc(discMax)
}

// C6: Stellar Swirl DMG by Vesna is elevated by 20%.
func (c *char) c6Init() {
	if c.Base.Cons < 6 {
		return
	}
	c.Core.Events.Subscribe(event.OnApplyAttack, func(args ...any) {
		atk := args[0].(*info.AttackEvent)
		if atk.Info.ActorIndex != c.Index() || atk.Info.AttackTag != attacks.AttackTagDirectStellarSwirl {
			return
		}
		atk.Info.Elevation += 0.2
	}, "vesna-c6-elev")
	c.Core.Events.Subscribe(event.OnSpecialReactionContrib, func(args ...any) {
		atk := args[1].(*info.AttackEvent)
		if atk.Info.ActorIndex != c.Index() || atk.Info.AttackTag != attacks.AttackTagReactionStellarSwirl {
			return
		}
		atk.Info.Elevation += 0.2
	}, "vesna-c6-elev-reaction")
}

func (c *char) c6OnLv3() {
	if c.Base.Cons < 6 {
		return
	}
	c.AddStatus(c6Key, c6Dur, true)
}

// transpose: C6 Windborne Sword: Transpose (tap NA within 5s of a Lv3 Windborne Sword).
func (c *char) transpose() (action.Info, error) {
	c.DeleteStatus(c6Key)
	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       "Windborne Sword: Transpose (C6)",
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagVesnaSword,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeSlash,
		Element:    attributes.Anemo,
		Durability: 25,
		Mult:       1.5,
	}
	c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 4), c6Hitmark, c6Hitmark)
	c.blade("Transpose Spirit Blade (C6)", 2, 2, attacks.AttackTagElementalArt, 5, c6Hitmark+10)
	if c.armed() {
		c.QueueCharTask(c.summonPinion, c6Hitmark)
	}
	return action.Info{
		Frames:          frames.NewAbilFunc(transposeFrames),
		AnimationLength: transposeFrames[action.InvalidAction],
		CanQueueAfter:   transposeFrames[action.ActionDash],
		State:           action.NormalAttackState,
	}, nil
}
