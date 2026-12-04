package electro

import (
	"github.com/genshinsim/gcsim/internal/characters/traveler/common"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

// same pickup delay as the amulets from Lightning Blade
const detonateAmuletDelay = 107

// Foreign Thundertrail (Song of the Welkin Moon: Act VIII - True Moon):
// Each time a nearby party member unleashes an Elemental Burst, the Traveler gains 1 stack of Blade
// of Resounding Thunder (max 3). A Charged Attack at 3 stacks consumes them and becomes Charged
// Attack: Detonate.
func (c *Traveler) trueMoonInit() {
	if !c.trueMoon.Enabled {
		return
	}
	c.Core.Events.Subscribe(event.OnBurst, func(args ...any) {
		c.trueMoon.Add(1)
	}, "travelerelectro-truemoon")
}

// Charged Attack: Detonate: each hit deals extra Electro DMG equal to 100% of ATK (see ChargeAttack).
// 3s after hitting an opponent, 1 additional lightning strike deals Electro DMG equal to 200% of ATK
// and creates 1 Abundance Amulet. This DMG is considered Charged Attack DMG.
func (c *Traveler) detonateCB() info.AttackCBFunc {
	done := false
	return func(a info.AttackCB) {
		if done || a.Target.Type() != info.TargettableEnemy {
			return
		}
		done = true
		c.Core.Tasks.Add(func() {
			ai := common.ExtraCAHit(c.CharWrapper, "Detonate (Lightning Strike)", attributes.Electro, 2.0)
			c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.PrimaryTarget(), nil, 3), 0, 0)

			c.abundanceAmulets++
			c.Core.Log.NewEvent("travelerelectro abundance amulet generated (detonate)", glog.LogCharacterEvent, c.Index()).
				Write("amulets", c.abundanceAmulets)
			c.Core.Tasks.Add(func() {
				c.collectAmulets(c.Core.Player.ActiveChar())
			}, detonateAmuletDelay)
		}, 3*60)
	}
}
