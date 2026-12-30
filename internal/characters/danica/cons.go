package danica

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	c1ICDKey = "danica-c1-icd"
	c4ICDKey = "danica-c4-icd"
	edictKey = "danica-cleansing-edict"
	edictDur = 6 * 60
)

// c1OnSpecial: 20 Energy on Will to Purge / Will to Protect, once every 14s.
func (c *char) c1OnSpecial() {
	if c.Base.Cons < 1 || c.StatusIsActive(c1ICDKey) {
		return
	}
	c.AddStatus(c1ICDKey, 14*60, true)
	c.AddEnergy("danica-c1", 20)
}

// edict: Cleansing Edict, 6s after the Will to Protect of C2: skill[hold=1] (in the game a held Normal Attack) is a Will to
// Purge with 150% DMG that needs no Will.
func (c *char) edict() bool { return c.StatusIsActive(edictKey) }

func (c *char) holdPurge(p map[string]int) bool {
	return p["hold"] > 0 && c.edict() && c.anchorActive()
}

// resetChorus: 10 Raise a Chorus stacks for every party member when the Storm Anchor is summoned or its duration is
// reset, and with the hold Will to Purge.
func (c *char) resetChorus() {
	if c.Base.Cons < 2 {
		return
	}
	for i := range c.chorus {
		c.chorus[i] = 10
	}
}

// c2Init: on entering combat (the start of the sim) the next swap-in triggers Will to Protect, see swapHooks.
// Raise a Chorus: holders add 80% of Danica's ATK to Stellar-Conduct DMG (1 stack); Danica in Cleaner form consumes 2 stacks
// for 500% of her ATK and gets nothing with only 1 left. The stacks end with the Storm Anchor.
func (c *char) c2Init() {
	if c.Base.Cons < 2 {
		return
	}
	c.entry = true
	c.Core.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		atk := args[1].(*info.AttackEvent)
		if atk.Info.AttackTag != attacks.AttackTagDirectStellarConduct || !c.anchorActive() {
			return
		}
		i := atk.Info.ActorIndex
		if c.chorus[i] <= 0 {
			return
		}
		if i == c.Index() && c.form == formCleaner {
			if c.chorus[i] >= 2 {
				c.chorus[i] -= 2
				atk.Info.FlatDmg += 5 * c.TotalAtk()
			}
			return
		}
		c.chorus[i]--
		atk.Info.FlatDmg += 0.8 * c.TotalAtk()
	}, "danica-c2-chorus")
}

// c4: Cleaner also creates a Royal Aegis (until she leaves the form or the field); the shielded active character's
// Stellar-Conduct DMG gives the other party members 3 Energy (3.5s ICD).
func (c *char) c4OnCleaner() {
	if c.Base.Cons < 4 {
		return
	}
	c.addAegis(3600 * 60)
}

func (c *char) c4OnLeaveField() {
	if c.form == formCleaner && c.aegis != nil {
		c.aegis.Expires = c.Core.F
		c.aegis = nil
	}
}

func (c *char) c4Init() {
	if c.Base.Cons < 4 {
		return
	}
	c.Core.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		atk := args[1].(*info.AttackEvent)
		if atk.Info.AttackTag != attacks.AttackTagDirectStellarConduct || atk.Info.ActorIndex != c.Core.Player.Active() {
			return
		}
		if c.aegis == nil || c.aegis.Expires <= c.Core.F || c.StatusIsActive(c4ICDKey) {
			return
		}
		c.AddStatus(c4ICDKey, 3.5*60, true)
		for _, x := range c.Core.Player.Chars() {
			if x.Index() != atk.Info.ActorIndex {
				x.AddEnergy("danica-c4", 3)
			}
		}
	}, "danica-c4")
}

// c6: Stellar-Conduct DMG elevated by 15% while the Anchor is out; Royal Guard: active member Stellar-Conduct
// DMG +10% per 1000 Danica ATK (max 40%); Cleaner: Will to Purge CR +2.5% / CD +25% per 500 ATK (10% / 100%).
func (c *char) c6Init() {
	if c.Base.Cons < 6 {
		return
	}
	c.Core.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		atk := args[1].(*info.AttackEvent)
		if atk.Info.AttackTag != attacks.AttackTagDirectStellarConduct || !c.anchorActive() {
			return
		}
		atk.Info.Elevation += 0.15
	}, "danica-c6-elev")
	for _, x := range c.Core.Player.Chars() {
		this := x
		this.AddReactBonusMod(character.ReactBonusMod{
			Base: modifier.NewBase("danica-c6-guard", -1),
			Amount: func(ai info.AttackInfo) float64 {
				if ai.AttackTag != attacks.AttackTagDirectStellarConduct || !c.inGuard() || c.Core.Player.Active() != this.Index() {
					return 0
				}
				return min(c.baseAtk()/1000*0.1, 0.4)
			},
		})
	}
	m := make([]float64, attributes.EndStatType)
	c.AddAttackMod(character.AttackMod{
		Base: modifier.NewBase("danica-c6-purge", -1),
		Amount: func(atk *info.AttackEvent, _ info.Target) []float64 {
			if c.form != formCleaner || atk.Info.Abil != "Will to Purge"+stellarLabel {
				return nil
			}
			steps := c.baseAtk() / 500
			m[attributes.CR] = min(0.025*steps, 0.1)
			m[attributes.CD] = min(0.25*steps, 1)
			return m
		},
	})
}

func (c *char) c6PurgeCrit() info.AttackCBFunc { return nil }
