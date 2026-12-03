package mitya

import (
	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

// Measured: a Charged Attack from neutral lands 52-55f after the press (16 tries).
// Gradient Detonation (user recording 2026-11-29, 3 solo tries): the first beacon hit lands 36-39f after the
// detonation hit, later beacons ~21f apart (20-22f), and he is standing again ~30f after the last beacon.
// The press -> detonation hit (46f) is still from the earlier party recording.
const (
	chargeHitmark      = 53
	detonationHitmark  = 46
	detonationFirstSSC = 38
	detonationSSCGap   = 21
	detonationRecovery = 30
)

var chargeFrames []int

func init() {
	chargeFrames = frames.InitAbilSlice(72)
	chargeFrames[action.ActionAttack] = 66
	chargeFrames[action.ActionSkill] = 62
	chargeFrames[action.ActionBurst] = 62
	// Measured 2026-11-29 (3 tries each, from the HUD lock): CA -> dash 38-44f, CA -> swap 45-48f.
	chargeFrames[action.ActionDash] = 42
	chargeFrames[action.ActionJump] = 42
	chargeFrames[action.ActionSwap] = 46
}

func (c *char) detonationReady() bool {
	return c.core == coreOverload && c.beaconCount() > 0
}

func (c *char) ChargeAttack(p map[string]int) (action.Info, error) {
	if c.detonationReady() {
		return c.detonation(p)
	}
	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       "Charge Attack",
		AttackTag:  attacks.AttackTagExtra,
		ICDTag:     attacks.ICDTagExtraAttack,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Electro,
		Durability: 25,
		Mult:       charge[c.TalentLvlAttack()],
	}
	c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.PrimaryTarget(), nil, 3), chargeHitmark, chargeHitmark)
	return action.Info{
		Frames:          frames.NewAbilFunc(chargeFrames),
		AnimationLength: chargeFrames[action.InvalidAction],
		CanQueueAfter:   chargeFrames[action.ActionDash],
		State:           action.ChargeAttackState,
	}, nil
}

// ticksWhileFiring: generation ticks that land between the first and the last beacon hit (each one adds a hit).
func (c *char) ticksWhileFiring(n int) int {
	if c.genSrc < 0 || n == 0 {
		return 0
	}
	first := c.Core.F + detonationHitmark + detonationFirstSSC
	k := (c.Core.F-c.genSrc)/genInterval + 1
	extra := 0
	for t := c.genSrc + k*genInterval; t <= c.genUntil; t += genInterval {
		if t <= first {
			continue
		}
		if t >= first+(n+extra-1)*detonationSSCGap+detonationSSCGap {
			break
		}
		extra++
	}
	return extra
}

// detonation: special Charged Attack Gradient Detonation. One Electro hit, then while held one beacon is consumed
// per tick, each dealing Stellar-Conduct DMG. Param beacons=N stops after N beacons (default: all).
func (c *char) detonation(p map[string]int) (action.Info, error) {
	n := c.beaconCount()
	limited := false
	if v, ok := p["beacons"]; ok && v > 0 && v < n {
		n = v
		limited = true
	}
	// A beacon generated while he is firing is fired too: with 4 beacons at the cap, pressing the Charged
	// Attack right as the 4th one appears fires 5 (the next 1.5s generation tick lands mid-fire). Guides call
	// this "5강공" (YouTube zlS4fFs9SYg). Ticks that land before the first beacon is taken are lost at the cap.
	if !limited {
		n += c.ticksWhileFiring(n)
	}
	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       "Gradient Detonation",
		AttackTag:  attacks.AttackTagExtra,
		ICDTag:     attacks.ICDTagExtraAttack,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Electro,
		Durability: 25,
		Mult:       detonation[c.TalentLvlAttack()],
	}
	ap := combat.NewCircleHitOnTarget(c.Core.Combat.PrimaryTarget(), nil, 4)
	c.Core.QueueAttack(ai, ap, detonationHitmark, detonationHitmark)

	tl := c.TalentLvlAttack()
	for i := 0; i < n; i++ {
		c.QueueCharTask(func() {
			if !c.takeBeacon() {
				return
			}
			c.sscHit("Gradient Detonation Beacon", detonationSSC[tl], ap, 0)
		}, detonationHitmark+detonationFirstSSC+i*detonationSSCGap)
	}

	total := detonationHitmark + detonationFirstSSC + (n-1)*detonationSSCGap + detonationRecovery
	return action.Info{
		Frames:          func(action.Action) int { return total },
		AnimationLength: total,
		CanQueueAfter:   total,
		State:           action.ChargeAttackState,
	}, nil
}
