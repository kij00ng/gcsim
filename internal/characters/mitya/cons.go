package mitya

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
	"github.com/genshinsim/gcsim/pkg/reactable"
)

const (
	c1EnergyICDKey = "mitya-c1-energy-icd"
	c1EnergyICD    = 8 * 60
	c2ShredKey     = "mitya-c2-shred"
)

// C1: beacon cap 5 and +1 beacon on skill (beacons.go/skill.go); active character CRIT DMG +40% while the core
// exists; 10 Energy when a beacon is created (8s ICD).
func (c *char) c1Init() {
	if c.Base.Cons < 1 {
		return
	}
	m := make([]float64, attributes.EndStatType)
	m[attributes.CD] = 0.4
	for _, x := range c.Core.Player.Chars() {
		this := x
		x.AddStatMod(character.StatMod{
			Base:         modifier.NewBase("mitya-c1", -1),
			AffectedStat: attributes.CD,
			Amount: func() []float64 {
				if c.core == coreNone || c.Core.Player.Active() != this.Index() {
					return nil
				}
				return m
			},
		})
	}
}

func (c *char) c1OnBeacon() {
	if c.Base.Cons < 1 || c.StatusIsActive(c1EnergyICDKey) {
		return
	}
	c.AddStatus(c1EnergyICDKey, c1EnergyICD, false)
	c.AddEnergy("mitya-c1", 10)
}

// C2: while the core exists, opponents in a Polestar Field have -20% Cryo/Electro RES; Steady: party +123 EM;
// Overloaded: active character +234 EM.
func (c *char) c2Init() {
	if c.Base.Cons < 2 {
		return
	}
	for _, x := range c.Core.Player.Chars() {
		this := x
		m := make([]float64, attributes.EndStatType)
		x.AddStatMod(character.StatMod{
			Base:         modifier.NewBase("mitya-c2-em", -1),
			AffectedStat: attributes.EM,
			Amount: func() []float64 {
				switch c.core {
				case coreSteady:
					m[attributes.EM] = 123
				case coreOverload:
					if c.Core.Player.Active() != this.Index() {
						return nil
					}
					m[attributes.EM] = 234
				default:
					return nil
				}
				return m
			},
		})
	}
	c.Core.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		if c.core == coreNone || !c.StatusIsActive(reactable.PolestarFieldKey) {
			return
		}
		t, ok := args[0].(info.Enemy)
		if !ok {
			return
		}
		for _, ele := range []attributes.Element{attributes.Cryo, attributes.Electro} {
			t.AddResistMod(info.ResistMod{
				Base:  modifier.NewBaseWithHitlag(c2ShredKey+"-"+ele.String(), 60),
				Ele:   ele,
				Value: -0.2,
			})
		}
	}, "mitya-c2-shred")
}

// C4: every 5 beacons consumed while the core exists -> 300% EM Stellar-Conduct hit from the core.
func (c *char) c4OnConsume() {
	if c.Base.Cons < 4 || c.coreConsumed%5 != 0 {
		return
	}
	c.sscHit("Isotopes Born of Decay (C4)", 3, c.coreArea(), 0)
}

// C6: Steady core DMG x1.15; Overloaded core: 34% chance for a new beacon when one is consumed; party
// Stellar-Conduct DMG elevated by 20%.
func (c *char) c6SteadyMult() float64 {
	if c.Base.Cons >= 6 {
		return 1.15
	}
	return 1
}

func (c *char) c6OnConsume() {
	if c.Base.Cons < 6 || c.core != coreOverload {
		return
	}
	if c.Core.Rand.Float64() < 0.34 {
		c.QueueCharTask(func() { c.addBeacon("c6") }, 1)
	}
}

func (c *char) c6Init() {
	if c.Base.Cons < 6 {
		return
	}
	c.Core.Events.Subscribe(event.OnApplyAttack, func(args ...any) {
		atk := args[0].(*info.AttackEvent)
		if atk.Info.AttackTag == attacks.AttackTagDirectStellarConduct {
			atk.Info.Elevation += 0.2
		}
	}, "mitya-c6-elev")
}
