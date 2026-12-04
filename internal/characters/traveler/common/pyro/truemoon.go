package pyro

import "github.com/genshinsim/gcsim/pkg/core/event"

// Foreign Starfire (Song of the Welkin Moon: Act VIII - True Moon):
// When nearby party members trigger a Nightsoul Burst, the Traveler gains 1 stack of Blade of the
// Sacred Flame (max 2). A Charged Attack at 2 stacks consumes them and becomes Charged Attack: Inferno,
// whose hits deal extra Nightsoul-aligned Pyro DMG equal to 200% of ATK (see ChargeAttack).
func (c *Traveler) trueMoonInit() {
	if !c.trueMoon.Enabled {
		return
	}
	c.Core.Events.Subscribe(event.OnNightsoulBurst, func(args ...any) {
		c.trueMoon.Add(1)
	}, "travelerpyro-truemoon")
}
