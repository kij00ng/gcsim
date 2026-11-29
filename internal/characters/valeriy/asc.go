package valeriy

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/enemy"
)

// directiveInit: Offensive Directive. Each stack boosts one Electro DMG instance dealt by the active character
// (per opponent hit) by a flat amount based on Valeriy's ATK. In Radiance: Stellar-Conduct only Stellar-Conduct
// DMG consumes stacks and the bonus is larger. A4 (Into the Breach) adds 0.3% ATK (0.9% in Radiance) per
// Impact Momentum the mortar consumed.
func (c *char) directiveInit() {
	c.Core.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		if c.directive <= 0 || c.Core.F > c.directiveEnd {
			return
		}
		if _, ok := args[0].(*enemy.Enemy); !ok {
			return
		}
		atk := args[1].(*info.AttackEvent)
		if atk.Info.Element != attributes.Electro || atk.Info.ActorIndex != c.Core.Player.Active() {
			return
		}
		rad := c.radiance()
		ssc := atk.Info.AttackTag == attacks.AttackTagDirectStellarConduct
		if rad && !ssc {
			return
		}
		tl := c.TalentLvlAttack()
		pct := directiveElectro[tl]
		per := 0.003
		if rad {
			pct = directiveSSC[tl]
			per = 0.009
		}
		if c.Base.Ascension < 4 {
			per = 0
		}
		bonus := c.TotalAtk() * (pct + per*c.directiveUsed)
		atk.Info.FlatDmg += bonus
		c.directive--
		c.Core.Log.NewEvent("valeriy offensive directive consumed", glog.LogCharacterEvent, c.Index()).
			Write("abil", atk.Info.Abil).
			Write("bonus", bonus).
			Write("left", c.directive)
	}, "valeriy-directive")
}

// a1Init: Advance With the Creeping Barrage. While the shells are falling, another active character's Electro hit
// grants 5 Impact Momentum, up to 80 per burst (104 at C4).
func (c *char) a1Init() {
	if c.Base.Ascension < 1 {
		return
	}
	limit := 80.0
	if c.Base.Cons >= 4 {
		limit = 104
	}
	c.Core.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		if c.Core.F > c.shellUntil || c.a1Gained >= limit {
			return
		}
		atk := args[1].(*info.AttackEvent)
		if atk.Info.Element != attributes.Electro || atk.Info.ActorIndex == c.Index() ||
			atk.Info.ActorIndex != c.Core.Player.Active() {
			return
		}
		// the 104 cap at C4 is 80 x the 1.3 gain efficiency, so count what is actually gained
		mult := 1.0
		if c.Base.Cons >= 4 {
			mult = 1.3
		}
		gain := min(5*mult, limit-c.a1Gained)
		c.a1Gained += gain
		c.addMomentum("creeping-barrage", gain/mult)
	}, "valeriy-a1")
}
