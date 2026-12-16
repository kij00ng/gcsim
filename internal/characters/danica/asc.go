package danica

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
	"github.com/genshinsim/gcsim/pkg/reactable"
)

// stellarInit: Stellar Jubilee: Nothing Overlooked. Superconduct becomes Stellar-Conduct; Base Stellar-Conduct
// DMG +0.7% per 100 of Danica's ATK (max 14%).
func (c *char) stellarInit() {
	c.Core.Flags.Custom[reactable.StellarConductEnableKey] = 1
	c.Core.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		atk := args[1].(*info.AttackEvent)
		if atk.Info.AttackTag != attacks.AttackTagDirectStellarConduct {
			return
		}
		atk.Info.BaseDmgBonus += min(c.TotalAtk()/100*0.007, 0.14)
	}, "danica-stellar-base")
}

// a1Init: Hymn of Ancient Waves. Opponents near the Storm Anchor: Electro RES -15%; in Radiance a further
// Electro RES -15% and Cryo RES -30%. The Anchor follows the active character, so "near" = around the player.
func (c *char) a1Init() {}

func (c *char) shredTick(src int) func() {
	return func() {
		if c.anchorSrc != src || !c.anchorActive() {
			return
		}
		if c.Base.Ascension >= 1 {
			rad := c.radiance()
			for _, e := range c.Core.Combat.EnemiesWithinArea(combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 10), nil) {
				ele := -0.15
				if rad {
					ele = -0.30
					e.AddResistMod(info.ResistMod{
						Base:  modifier.NewBaseWithHitlag("danica-a1-cryo", shredInterval+1),
						Ele:   attributes.Cryo,
						Value: -0.30,
					})
				}
				e.AddResistMod(info.ResistMod{
					Base:  modifier.NewBaseWithHitlag("danica-a1-electro", shredInterval+1),
					Ele:   attributes.Electro,
					Value: ele,
				})
			}
		}
		c.Core.Tasks.Add(c.shredTick(src), shredInterval)
	}
}

// a4Stacks: Time to Clean House. Each Will to Purge in the current Cleaner form: ATK SPD +20% and Storm
// Anchor Normal Attack hits give +25 Will (max 3 stacks).
func (c *char) a4Stacks() int {
	if c.Base.Ascension < 4 || c.form != formCleaner {
		return 0
	}
	return c.purgeStacks
}

func (c *char) a4Init() {
	if c.Base.Ascension < 4 {
		return
	}
	spd := make([]float64, attributes.EndStatType)
	c.AddStatMod(character.StatMod{
		Base:         modifier.NewBase("danica-a4-atkspd", -1),
		AffectedStat: attributes.AtkSpd,
		Amount: func() []float64 {
			n := c.a4Stacks()
			if n == 0 {
				return nil
			}
			spd[attributes.AtkSpd] = 0.2 * float64(n)
			return spd
		},
	})
	atk := make([]float64, attributes.EndStatType)
	atk[attributes.ATKP] = 0.2
	c.AddStatMod(character.StatMod{
		Base:         modifier.NewBase("danica-a4-atk", -1),
		AffectedStat: attributes.ATKP,
		Amount: func() []float64 {
			if !c.inGuard() {
				return nil
			}
			return atk
		},
	})
}

func (c *char) a4OnProtect() {}
