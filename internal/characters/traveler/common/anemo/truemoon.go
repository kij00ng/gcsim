package anemo

import (
	"slices"

	"github.com/genshinsim/gcsim/internal/characters/traveler/common"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/enemy"
)

// Foreign Windwrath (Song of the Welkin Moon: Act VIII - True Moon):
// When a Pyro, Hydro, Cryo or Electro attack from a nearby party member hits an opponent, the
// Traveler gains 1 stack of Blade of the Dawn Breeze; each element can grant only 1 stack. A Charged
// Attack at 2 or more stacks consumes them and becomes Charged Attack: Whirlwind. While the effect is
// active (assumed: its 15s cooldown), no stacks are gained.
func (c *Traveler) trueMoonInit() {
	if !c.trueMoon.Enabled {
		return
	}
	c.Core.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		if _, ok := args[0].(*enemy.Enemy); !ok {
			return
		}
		atk := args[1].(*info.AttackEvent)
		e := atk.Info.Element
		switch e {
		case attributes.Pyro, attributes.Hydro, attributes.Cryo, attributes.Electro:
		default:
			return
		}
		if c.trueMoon.OnCD() || slices.Contains(c.whirlwindEles, e) {
			return
		}
		c.whirlwindEles = append(c.whirlwindEles, e)
		c.trueMoon.Add(1)
	}, "traveleranemo-truemoon")
}

// Charged Attack: Whirlwind: each hit deals extra Anemo DMG equal to 60% of ATK (see ChargeAttack).
// Each consumed stack summons a Blade Wind of the matching element that deals 50% of ATK as DMG of
// that element. This DMG is considered Charged Attack DMG.
func (c *Traveler) whirlwindAfter(int) {
	eles := c.whirlwindEles
	c.whirlwindEles = nil
	last := chargeHitmarks[c.gender][len(chargeHitmarks[c.gender])-1]
	for _, e := range eles {
		ai := common.ExtraCAHit(c.CharWrapper, "Blade Wind ("+e.String()+")", e, 0.5)
		c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.PrimaryTarget(), nil, 3), last, last)
	}
}
