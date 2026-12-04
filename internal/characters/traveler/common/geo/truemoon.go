package geo

import (
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

const (
	rockfellStackICDKey = "travelergeo-rockfell-stack-icd"
	rockfellShieldKey   = "travelergeo-rockfell-shield"
)

// Foreign Adamantine (Song of the Welkin Moon: Act VIII - True Moon):
// When a nearby party member becomes shielded, when a shield is replaced, or when a Geo Construct is
// created, the Traveler gains 1 stack of Blade of Archaic Petra (once per second, max 3 stacks). A
// Charged Attack at 3 stacks consumes them and becomes Charged Attack: Rockfell.
func (c *Traveler) trueMoonInit() {
	if !c.trueMoon.Enabled {
		return
	}
	gain := func(args ...any) {
		if c.StatusIsActive(rockfellStackICDKey) {
			return
		}
		c.AddStatus(rockfellStackICDKey, 60, false)
		c.trueMoon.Add(1)
	}
	c.Core.Events.Subscribe(event.OnShielded, gain, "travelergeo-truemoon-shield")
	c.Core.Events.Subscribe(event.OnConstructSpawned, gain, "travelergeo-truemoon-construct")
}

// Charged Attack: Rockfell: each hit deals extra Geo DMG equal to 120% of ATK (see ChargeAttack).
// For 15s after hitting an opponent, nearby party members' Shield Strength is increased by 20%.
func (c *Traveler) rockfellCB() info.AttackCBFunc {
	done := false
	return func(a info.AttackCB) {
		if done || a.Target.Type() != info.TargettableEnemy {
			return
		}
		done = true
		c.Core.Player.Shields.AddShieldBonusMod(rockfellShieldKey, 15*60, func() (float64, bool) {
			return 0.2, false
		})
	}
}
