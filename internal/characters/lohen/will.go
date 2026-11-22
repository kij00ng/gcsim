package lohen

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/enemy"
)

const (
	willHitRatio    = 10.0 // a hit of >= 1000% of Lohen's Base ATK counts as a "success"
	willSuccess     = 20.0
	willFail        = 1.0
	willA1Ratio     = 30.0 // A1: >= 3000% of Base ATK adds an extra 60
	willA1Extra     = 60.0
	willGainICD     = 6 // the datamined gain modifiers are unique for 0.1s
	particleICDKey  = "lohen-particle-icd"
	particleICDTime = 2 * 60
)

// willInit: while Lohen is in Masterstroke, DMG dealt by the other party members accumulates Will to Win.
func (c *char) willInit() {
	c.Core.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		if !c.inMasterstroke() {
			return
		}
		if _, ok := args[0].(*enemy.Enemy); !ok {
			return
		}
		atk := args[1].(*info.AttackEvent)
		if atk.Info.ActorIndex == c.Index() {
			return
		}
		dmg := args[2].(float64)
		base := c.Stat(attributes.BaseATK)
		eff := 1.0
		if c.Base.Cons >= 1 {
			eff = 5
		}
		f := c.Core.F
		if dmg >= willHitRatio*base {
			if c.willICD[0] <= f {
				c.willICD[0] = f + willGainICD
				c.addWill(willSuccess * eff)
			}
		} else if c.willICD[1] <= f {
			c.willICD[1] = f + willGainICD
			c.addWill(willFail * eff)
		}
		if c.Base.Ascension >= 1 && dmg >= willA1Ratio*base && c.willICD[2] <= f {
			c.willICD[2] = f + willGainICD
			c.addWill(willA1Extra * eff)
		}
	}, "lohen-will")
}

func (c *char) addWill(amt float64) {
	c.will = min(c.will+amt, c.willMax())
}

// willBonus returns the multiplier from Will to Win for an Etched/burst hit.
func willBonus(will, perPoint float64) float64 {
	return 1 + will*perPoint
}

// particleInit: datamined rule, 1 Cryo particle per 2s on Cryo Normal/Charged/Plunge/Skill hits.
func (c *char) particleInit() {
	c.Core.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		if _, ok := args[0].(*enemy.Enemy); !ok {
			return
		}
		atk := args[1].(*info.AttackEvent)
		if atk.Info.ActorIndex != c.Index() || atk.Info.Element != attributes.Cryo {
			return
		}
		switch atk.Info.AttackTag {
		case attacks.AttackTagNormal, attacks.AttackTagExtra, attacks.AttackTagPlunge, attacks.AttackTagElementalArt:
		default:
			return
		}
		if c.StatusIsActive(particleICDKey) {
			return
		}
		c.AddStatus(particleICDKey, particleICDTime, true)
		c.Core.QueueParticle(c.Base.Key.String(), 1, attributes.Cryo, c.ParticleDelay)
	}, "lohen-particles")
}
