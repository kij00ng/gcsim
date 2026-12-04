package dendro

import (
	"fmt"

	"github.com/genshinsim/gcsim/internal/characters/traveler/common"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

const (
	verdessenceCoreICDKey = "travelerdendro-verdessence-core-icd"
	verdessenceDewICDKey  = "travelerdendro-verdessence-dew-icd"
)

// Foreign Verdalume (Song of the Welkin Moon: Act VIII - True Moon):
// When Dendro Cores (including Bountiful Cores and Seeds of Deceit) appear nearby, or when the party
// obtains Verdant Dew, the Traveler gains 1 stack of Blade of Verdant Viridis (each way at most once
// every 4s, max 3 stacks). A Charged Attack at 3 stacks consumes them and becomes Charged Attack:
// Verdessence.
func (c *Traveler) trueMoonInit() {
	if !c.trueMoon.Enabled {
		return
	}
	c.Core.Events.Subscribe(event.OnDendroCore, func(args ...any) {
		if c.StatusIsActive(verdessenceCoreICDKey) {
			return
		}
		c.AddStatus(verdessenceCoreICDKey, 4*60, false)
		c.trueMoon.Add(1)
	}, "travelerdendro-truemoon-core")

	// there is no event for gaining Verdant Dew, so watch the count
	last := c.Core.Player.VerdantDew()
	c.Core.Events.Subscribe(event.OnTick, func(args ...any) {
		cur := c.Core.Player.VerdantDew()
		if cur > last && !c.StatusIsActive(verdessenceDewICDKey) {
			c.AddStatus(verdessenceDewICDKey, 4*60, false)
			c.trueMoon.Add(1)
		}
		last = cur
	}, "travelerdendro-truemoon-dew")
}

// Charged Attack: Verdessence: each hit deals extra Dendro DMG equal to 80% of ATK (see
// ChargeAttack). 2 Vinecores are created on the spot and explode after 4s and 8s, each dealing Dendro
// DMG equal to 120% of ATK. This DMG is considered Charged Attack DMG.
func (c *Traveler) verdessenceAfter(int) {
	ap := combat.NewCircleHitOnTarget(c.Core.Combat.Player(), info.Point{Y: 1}, 3)
	first := chargeHitmarks[c.gender][0]
	for i, delay := range []int{4 * 60, 8 * 60} {
		ai := common.ExtraCAHit(c.CharWrapper, fmt.Sprintf("Verdessence (Vinecore %v)", i+1), attributes.Dendro, 1.2)
		c.Core.QueueAttack(ai, ap, first, first+delay)
	}
}
