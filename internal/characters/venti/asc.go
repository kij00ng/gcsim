package venti

import (
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	hexExtendICDKey = "venti-hexerei-extend-icd"
	hexStormeyeKey  = "venti-hexerei-stormeye"
	hexBuffDur      = 4 * 60
	hexStormeyeMult = 1.35
)

// A1 is not implemented and will likely never be implemented:
// Holding Skyward Sonnet creates an upcurrent that lasts for 20s.

// Regenerates 15 Energy for Venti after the effects of Wind's Grand Ode end.
// If an Elemental Absorption occurred, this also restores 15 Energy to all characters of that corresponding element in the party.
//
// - checks for ascension level in burst.go to avoid queuing this up only to fail the ascension level check
func (c *char) a4() {
	// the Stormeye was extended in the meantime
	if rest := c.burstEnd + a4Delay - c.Core.F; rest > 0 {
		c.Core.Tasks.Add(c.a4, rest)
		return
	}
	c.AddEnergy("venti-a4", 15)
	if c.qAbsorb == attributes.NoElement {
		return
	}
	for _, char := range c.Core.Player.Chars() {
		if char.Base.Element == c.qAbsorb {
			char.AddEnergy("venti-a4", 15)
		}
	}
}

// hexSecretRite reports whether Venti has the Hexerei: Secret Rite effects.
func (c *char) hexSecretRite() bool {
	return c.IsHexerei && c.Core.Player.GetHexereiCount() >= 2
}

// Hexerei: Secret Rite
// While the Stormeye created by the Elemental Burst Wind's Grand Ode is active, for 4s after a nearby active character
// triggers a Swirl or Stellar Swirl reaction, that character's DMG is increased by 50%, and Venti's Stormeye deals 135%
// of its original DMG.
func (c *char) hexInit() {
	if !c.hexSecretRite() {
		return
	}

	m := make([]float64, attributes.EndStatType)
	m[attributes.DmgP] = 0.5

	onSwirlBuff := func(args ...any) {
		if !c.StatusIsActive(burstKey) {
			return
		}
		if _, ok := args[0].(*enemy.Enemy); !ok {
			return
		}

		atk := args[1].(*info.AttackEvent)
		if atk.Info.ActorIndex != c.Core.Player.Active() {
			return
		}

		c.Core.Player.ByIndex(atk.Info.ActorIndex).AddAttackMod(character.AttackMod{
			Base: modifier.NewBaseWithHitlag("venti-hexerei-dmg", hexBuffDur),
			Amount: func(_ *info.AttackEvent, _ info.Target) []float64 {
				return m
			},
		})
		c.AddStatus(hexStormeyeKey, hexBuffDur, true)
	}

	c.Core.Events.Subscribe(event.OnSwirlPyro, onSwirlBuff, "venti-hexerei-on-swirl-pyro")
	c.Core.Events.Subscribe(event.OnSwirlHydro, onSwirlBuff, "venti-hexerei-on-swirl-hydro")
	c.Core.Events.Subscribe(event.OnSwirlElectro, onSwirlBuff, "venti-hexerei-on-swirl-electro")
	c.Core.Events.Subscribe(event.OnSwirlCryo, onSwirlBuff, "venti-hexerei-on-swirl-cryo")
	c.Core.Events.Subscribe(event.OnStellarSwirl, onSwirlBuff, "venti-hexerei-on-stellar-swirl")
}

// hexBurstMult is checked on every tick of the Stormeye, the absorbed ones included.
func (c *char) hexBurstMult() float64 {
	if c.StatusIsActive(hexStormeyeKey) {
		return hexStormeyeMult
	}
	return 1
}

// While the Stormeye is active, Venti's Normal Attacks are converted into Windsunder Arrows.
func (c *char) windsunderActive() bool {
	return c.hexSecretRite() && c.StatusIsActive(burstKey)
}

func (c *char) windsunderCB(a info.AttackCB) {
	if a.Target.Type() != info.TargettableEnemy {
		return
	}
	if c.Core.Player.Active() != c.Index() {
		return
	}
	c.c2OnWindsunderHit()
	c.hexExtendBurst()
}

// When Venti's Normal Attacks hit opponents, Stormeye's duration is increased by 1s, and its CD is increased by 0.5s.
// This effect can be triggered once every 0.1s and up to 2 times after each use of the Elemental Burst.
func (c *char) hexExtendBurst() {
	if !c.StatusIsActive(burstKey) {
		return
	}
	if c.burstExtensions >= burstMaxExtensions {
		return
	}
	if c.StatusIsActive(hexExtendICDKey) {
		return
	}
	c.AddStatus(hexExtendICDKey, 0.1*60, true)

	c.burstExtensions++
	c.burstEnd += burstExtension
	c.ExtendStatus(burstKey, burstExtension)
	c.ReduceActionCooldown(action.ActionBurst, -0.5*60)
	c.extendAbsorbedTicks()
}
