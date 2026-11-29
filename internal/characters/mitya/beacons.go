package mitya

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/reactable"
)

const (
	beaconDurBase  = 6 * 60  // ESTIMATE (the 4th ascension passive raises it to 10s)
	beaconDurA1    = 10 * 60 // measured: burst beacons vanish ~10.3s after the burst hit (Lv90, Explosive Reagent)
	genInterval    = 90      // 1 beacon every 1.5s
	genDur         = 3 * 60  // for 3s after a Stellar-Conduct (6s with an Overloaded core, 1st ascension passive)
	genDurOverload = 6 * 60
)

func (c *char) beaconCap() int {
	if c.Base.Cons >= 1 {
		return 5
	}
	return 4
}

func (c *char) beaconDur() int {
	if c.Base.Ascension >= 4 { // Explosive Reagent
		return beaconDurA1
	}
	return beaconDurBase
}

func (c *char) pruneBeacons() {
	live := c.beacons[:0]
	for _, e := range c.beacons {
		if e > c.Core.F {
			live = append(live, e)
		}
	}
	c.beacons = live
}

func (c *char) beaconCount() int {
	c.pruneBeacons()
	return len(c.beacons)
}

// addBeacon creates one Gradient Beacon. With a Steady State core on the field, a beacon created at full
// capacity is consumed by the core instead.
func (c *char) addBeacon(src string) {
	c.pruneBeacons()
	if len(c.beacons) >= c.beaconCap() {
		if c.core == coreSteady {
			c.coreConsumeHit()
		}
		return
	}
	c.beacons = append(c.beacons, c.Core.F+c.beaconDur())
	c.a1OnBeacon()
	c.c1OnBeacon()
	c.Core.Log.NewEvent("mitya gains gradient beacon", glog.LogCharacterEvent, c.Index()).
		Write("src", src).
		Write("beacons", len(c.beacons))
}

// takeBeacon consumes the oldest beacon. Returns false when none is left.
func (c *char) takeBeacon() bool {
	c.pruneBeacons()
	if len(c.beacons) == 0 {
		return false
	}
	c.beacons = c.beacons[1:]
	c.onBeaconConsumed()
	return true
}

func (c *char) onBeaconConsumed() {
	if c.core == coreNone {
		return
	}
	c.coreConsumed++
	c.c4OnConsume()
	c.c6OnConsume()
}

// sscHit queues a hit that counts as Stellar-Conduct reaction DMG scaling off Mitya's EM.
func (c *char) sscHit(abil string, emMult float64, ap info.AttackPattern, delay int) {
	ai := info.AttackInfo{
		ActorIndex:       c.Index(),
		Abil:             abil + " (Stellar-Conduct)",
		AttackTag:        attacks.AttackTagDirectStellarConduct,
		ICDTag:           attacks.ICDTagNone,
		ICDGroup:         attacks.ICDGroupDefault,
		StrikeType:       attacks.StrikeTypeDefault,
		Element:          attributes.Electro,
		UseEM:            true,
		Mult:             emMult,
		IgnoreDefPercent: 1,
	}
	c.Core.QueueAttack(ai, ap, delay, delay)
}

func (c *char) coreArea() info.AttackPattern {
	return combat.NewCircleHitOnTarget(c.Core.Combat.PrimaryTarget(), nil, 5)
}

// stellarInit: Stellar Jubilee: Top-Secret Protocol. Superconduct becomes Stellar-Conduct; each Stellar-Conduct
// creates 1 Gradient Beacon every 1.5s for 3s (refreshed by another one); Base Stellar-Conduct DMG +0.028% per EM
// (max 14%).
func (c *char) stellarInit() {
	c.Core.Flags.Custom[reactable.StellarConductEnableKey] = 1

	c.Core.Events.Subscribe(event.OnStellarConduct, func(args ...any) {
		dur := genDur
		if c.Base.Ascension >= 1 && c.core == coreOverload { // Baseline Stress Test
			dur = genDurOverload
		}
		c.genUntil = c.Core.F + dur
		if c.genSrc >= 0 {
			return // generator already running; the new end frame keeps it alive
		}
		c.genSrc = c.Core.F
		c.genTick(c.genSrc)
	}, "mitya-stellar-beacons")

	c.Core.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		atk := args[1].(*info.AttackEvent)
		if atk.Info.AttackTag != attacks.AttackTagDirectStellarConduct {
			return
		}
		atk.Info.BaseDmgBonus += min(c.Stat(attributes.EM)*0.00028, 0.14)
	}, "mitya-stellar-base")
}

func (c *char) genTick(src int) {
	c.Core.Tasks.Add(func() {
		if c.genSrc != src {
			return
		}
		if c.Core.F > c.genUntil {
			c.genSrc = -1
			return
		}
		c.addBeacon("stellar-conduct")
		c.genTick(src)
	}, genInterval)
}
