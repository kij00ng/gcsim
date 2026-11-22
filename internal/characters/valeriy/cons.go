package valeriy

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/enemy"
)

const (
	c1ICD    = 15 * 60
	c6Key    = "valeriy-c6-mark"
	c6MarkDu = 7 * 60
)

// C1: the mortar restores 6 Energy, +1.5 per 10 Momentum consumed beyond 40, max 15, once every 15s. (The first
// skill in combat granting +150% Momentum is in skill.go.)
func (c *char) c1OnMortar(used float64) {
	if c.Base.Cons < 1 || c.StatusIsActive(c1EnergyICDKey) {
		return
	}
	c.AddStatus(c1EnergyICDKey, c1ICD, false)
	extra := float64(int(max(used-40, 0)/10)) * 1.5
	c.AddEnergy("valeriy-c1", min(6+extra, 15))
}

// C6: mortar and shells deal double DMG (charge.go/burst.go); opponents they hit take Electro hits with +10%
// CRIT Rate for 7s, and Stellar-Conduct hits also get +40% CRIT DMG.
func (c *char) c6CB(a info.AttackCB) {
	if c.Base.Cons < 6 {
		return
	}
	e, ok := a.Target.(*enemy.Enemy)
	if !ok {
		return
	}
	e.AddStatus(c6Key, c6MarkDu, true)
}

func (c *char) c6Init() {
	if c.Base.Cons < 6 {
		return
	}
	c.Core.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		e, ok := args[0].(*enemy.Enemy)
		if !ok || !e.StatusIsActive(c6Key) {
			return
		}
		atk := args[1].(*info.AttackEvent)
		if atk.Info.Element != attributes.Electro {
			return
		}
		atk.Snapshot.Stats[attributes.CR] += 0.1
		if atk.Info.AttackTag == attacks.AttackTagDirectStellarConduct {
			atk.Snapshot.Stats[attributes.CD] += 0.4
		}
	}, "valeriy-c6")
}
