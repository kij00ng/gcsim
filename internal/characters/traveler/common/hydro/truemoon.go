package hydro

import (
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

const tideboundStackICDKey = "travelerhydro-tidebound-stack-icd"

// Foreign Aqualis (Song of the Welkin Moon: Act VIII - True Moon):
// When a nearby party member's current HP increases or decreases by 5%, the Traveler gains 1 stack of
// Blade of Many Waters (once every 4s, max 3). A Charged Attack at 3 stacks consumes them and becomes
// Charged Attack: Tidebound.
//
// HP changes are added up per character, so several small heals or drains also count once they reach
// 5% of that character's Max HP.
func (c *Traveler) trueMoonInit() {
	if !c.trueMoon.Enabled {
		return
	}
	acc := make([]float64, len(c.Core.Player.Chars()))
	track := func(idx int, amt float64) {
		if idx < 0 || idx >= len(acc) || amt <= 0 {
			return
		}
		maxHP := c.Core.Player.ByIndex(idx).MaxHP()
		if maxHP <= 0 {
			return
		}
		acc[idx] += amt / maxHP
		if acc[idx] < 0.05 || c.StatusIsActive(tideboundStackICDKey) {
			return
		}
		acc[idx] = 0
		c.AddStatus(tideboundStackICDKey, 4*60, false)
		c.trueMoon.Add(1)
	}
	c.Core.Events.Subscribe(event.OnHeal, func(args ...any) {
		// src, target, received, overheal, amount before debt
		track(args[1].(int), args[2].(float64)-args[3].(float64))
	}, "travelerhydro-truemoon-heal")
	c.Core.Events.Subscribe(event.OnPlayerHPDrain, func(args ...any) {
		di := args[0].(*info.DrainInfo)
		track(di.ActorIndex, di.Amount)
	}, "travelerhydro-truemoon-drain")
}

// Charged Attack: Tidebound: each hit deals extra Hydro DMG equal to 150% of ATK. While the
// Traveler's HP is at least 50%, 10% of Max HP is consumed and each hit deals another 100% of ATK.
// Below 50% HP, hitting an opponent heals the Traveler for 25% of Max HP once.
// Returns the extra multiplier for each hit.
func (c *Traveler) tideboundCost(special int) float64 {
	if special == 0 {
		return 0
	}
	if c.CurrentHPRatio() >= 0.5 {
		c.tideboundHeal = false
		c.Core.Player.Drain(info.DrainInfo{
			ActorIndex: c.Index(),
			Abil:       "Tidebound",
			Amount:     0.1 * c.MaxHP(),
		})
		return 2.5
	}
	c.tideboundHeal = true
	return 1.5
}

func (c *Traveler) tideboundCB() info.AttackCBFunc {
	if !c.tideboundHeal {
		return func(info.AttackCB) {}
	}
	done := false
	return func(a info.AttackCB) {
		if done || a.Target.Type() != info.TargettableEnemy {
			return
		}
		done = true
		c.Core.Player.Heal(info.HealInfo{
			Caller:  c.Index(),
			Target:  c.Index(),
			Message: "Tidebound",
			Type:    info.HealTypePercent,
			Src:     0.25,
		})
	}
}
