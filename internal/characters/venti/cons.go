package venti

import (
	"slices"

	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	c1HexICDKey       = "venti-c1-hex-icd"
	c2HexSkillBuffKey = "venti-c2-hex-skill-buff"
	c2HexICDKey       = "venti-c2-hex-icd"
	c6HexKey          = "venti-c6-hexerei-cd"
)

// C1:
// Fires 2 additional arrows per Aimed Shot, each dealing 33% of the original arrow's DMG.
func (c *char) c1(ai info.AttackInfo, hitmark, travel int) {
	if c.Base.Cons < 1 {
		return
	}

	ai.Abil += " (C1)"
	ai.Mult *= 0.33
	for range 2 {
		c.Core.QueueAttack(
			ai,
			combat.NewBoxHit(
				c.Core.Combat.Player(),
				c.Core.Combat.PrimaryTarget(),
				info.Point{Y: -0.5},
				0.1,
				1,
			),
			hitmark,
			hitmark+travel,
		)
	}
}

// C1, Hexerei:
// 2 extra arrows that track opponents will be fired per Windsunder Arrow, each dealing 20% of the original arrow's DMG.
// This effect can be triggered once every 0.25s.
func (c *char) c1Windsunder(ai info.AttackInfo, travel int) {
	if c.Base.Cons < 1 {
		return
	}
	if c.StatusIsActive(c1HexICDKey) {
		return
	}
	c.AddStatus(c1HexICDKey, 0.25*60, true)

	ai.Abil += " (C1)"
	ai.ICDTag = attacks.ICDTagVentiHexereiC1
	ai.ICDGroup = attacks.ICDGroupVentiHexereiC1
	ai.StrikeType = attacks.StrikeTypeDefault
	ai.Mult *= 0.2
	for range 2 {
		c.Core.QueueAttack(
			ai,
			combat.NewCircleHitOnTarget(c.Core.Combat.PrimaryTarget(), nil, 0.6),
			0,
			travel,
			c.windsunderCB,
		)
	}
}

// C2:
// Skyward Sonnet decreases opponents' Anemo RES and Physical RES by 12% for 10s.
// Opponents launched by Skyward Sonnet suffer an additional 12% Anemo RES and Physical RES decrease while airborne.
// TODO: the airborne part isn't implemented
func (c *char) c2(a info.AttackCB) {
	if c.Base.Cons < 2 {
		return
	}
	e, ok := a.Target.(*enemy.Enemy)
	if !ok {
		return
	}

	m := -0.12

	if c.IsHexerei {
		m = -0.24
	}

	e.AddResistMod(info.ResistMod{
		Base:  modifier.NewBaseWithHitlag("venti-c2-anemo", 600),
		Ele:   attributes.Anemo,
		Value: m,
	})
	e.AddResistMod(info.ResistMod{
		Base:  modifier.NewBaseWithHitlag("venti-c2-phys", 600),
		Ele:   attributes.Physical,
		Value: m,
	})
}

// C2, Hexerei:
// After unleashing the Elemental Burst Wind's Grand Ode, Venti gains the Wherever a Breeze Blows effect, and the cooldown
// for his Elemental Skill Skyward Sonnet is reset. After a Windsunder Arrow hits an opponent, there is also a 25% chance
// for Venti to gain the Wherever a Breeze Blows effect.
func (c *char) c2OnBurst() {
	if c.Base.Cons < 2 {
		return
	}
	if !c.IsHexerei {
		return
	}
	c.AddStatus(c2HexSkillBuffKey, 15*60, true)
	c.ResetActionCooldown(action.ActionSkill)
}

// One roll every 0.1s; the 6th roll in a row that fails grants the effect anyway.
func (c *char) c2OnWindsunderHit() {
	if c.Base.Cons < 2 {
		return
	}
	if c.StatusIsActive(c2HexICDKey) {
		return
	}
	c.AddStatus(c2HexICDKey, 0.1*60, true)

	if c.Core.Rand.Float64() >= 0.25 {
		c.c2Fails++
		if c.c2Fails < 6 {
			return
		}
	}
	c.c2Fails = 0
	c.AddStatus(c2HexSkillBuffKey, 15*60, true)
}

// Wherever a Breeze Blows
// When pressing to unleash the Elemental Skill Skyward Sonnet, 300% of the original amount of DMG is dealt. This effect
// lasts for 15s and is removed after Venti presses to use the Elemental Skill Skyward Sonnet.
func (c *char) c2OnSkillPress(ai *info.AttackInfo) {
	if c.Base.Cons < 2 {
		return
	}
	if !c.StatusIsActive(c2HexSkillBuffKey) {
		return
	}
	c.DeleteStatus(c2HexSkillBuffKey)
	c.c2Fails = 0
	ai.Mult *= 3
}

// C4:
// When Venti picks up an Elemental Orb or Particle, he receives a 25% Anemo DMG Bonus for 10s.
func (c *char) c4() {
	if c.Base.Cons < 4 {
		return
	}
	c.c4bonus = make([]float64, attributes.EndStatType)
	c.c4bonus[attributes.AnemoP] = 0.25
	c.Core.Events.Subscribe(event.OnParticleReceived, func(args ...any) {
		// only trigger if Venti catches the particle
		if c.Core.Player.Active() != c.Index() {
			return
		}
		if c.IsHexerei {
			return
		}
		// apply C4 to Venti
		c.AddStatMod(character.StatMod{
			Base:         modifier.NewBaseWithHitlag("venti-c4", 600),
			AffectedStat: attributes.AnemoP,
			Amount: func() []float64 {
				return c.c4bonus
			},
		})
	}, "venti-c4")
}

// C4, Hexerei:
// After unleashing his Elemental Skill Skyward Sonnet or Elemental Burst Wind's Grand Ode, Venti and his own active party
// members gain a 25% Anemo DMG Bonus for 10s.
func (c *char) c4Hexerei() {
	if c.Base.Cons < 4 {
		return
	}
	if !c.IsHexerei {
		return
	}
	c.AddStatMod(character.StatMod{
		Base:         modifier.NewBaseWithHitlag("venti-c4-hexerei", 10*60),
		AffectedStat: attributes.AnemoP,
		Amount: func() []float64 {
			return c.c4bonus
		},
	})

	for _, char := range c.Core.Player.Chars() {
		if char.Index() == c.Index() {
			continue
		}

		char.AddAttackMod(character.AttackMod{
			Base: modifier.NewBaseWithHitlag("venti-c4-hexerei", 10*60),
			Amount: func(atk *info.AttackEvent, _ info.Target) []float64 {
				if atk.Info.ActorIndex != c.Core.Player.Active() {
					return nil
				}

				return c.c4bonus
			},
		})
	}
}

// C6:
// Targets who take DMG from Wind's Grand Ode have their Anemo RES decreased by 20%.
// If an Elemental Absorption occurred, then their RES towards the corresponding Element is also decreased by 20%.
func (c *char) makeC6CB(ele attributes.Element) info.AttackCBFunc {
	if c.Base.Cons < 6 {
		return nil
	}
	return func(a info.AttackCB) {
		e, ok := a.Target.(*enemy.Enemy)
		if !ok {
			return
		}
		e.AddResistMod(info.ResistMod{
			Base:  modifier.NewBaseWithHitlag("venti-c6-"+ele.String(), 600),
			Ele:   ele,
			Value: -0.20,
		})
	}
}

// C6, Hexerei:
// Additionally, the DMG Venti deals to these opponents will gain a CRIT DMG Bonus of 100%.
func (c *char) c6HexereiInit() {
	if c.Base.Cons < 6 {
		return
	}
	if !c.IsHexerei {
		return
	}

	c.c6HexBonus = make([]float64, attributes.EndStatType)
	c.c6HexBonus[attributes.CD] = 1
	for _, ele := range []attributes.Element{attributes.Pyro, attributes.Hydro, attributes.Cryo, attributes.Electro, attributes.Anemo} {
		c.c6ResistModRange = append(c.c6ResistModRange, "venti-c6-"+ele.String())
	}

	affected := func(t info.Target) bool {
		e, ok := t.(*enemy.Enemy)
		return ok && slices.ContainsFunc(c.c6ResistModRange, e.ResistModIsActive)
	}

	c.AddAttackMod(character.AttackMod{
		Base: modifier.NewBase(c6HexKey, -1),
		Amount: func(_ *info.AttackEvent, t info.Target) []float64 {
			if !affected(t) {
				return nil
			}
			return c.c6HexBonus
		},
	})

	// his part of the Lunar/Stellar reaction DMG
	c.Core.Events.Subscribe(event.OnSpecialReactionContrib, func(args ...any) {
		atk, ok := args[1].(*info.AttackEvent)
		if !ok || atk.Info.ActorIndex != c.Index() {
			return
		}
		if !affected(args[0].(info.Target)) {
			return
		}
		atk.Snapshot.Stats[attributes.CD] += c.c6HexBonus[attributes.CD]
	}, c6HexKey)
}
