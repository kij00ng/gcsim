package mitya

import (
	tmpl "github.com/genshinsim/gcsim/internal/template/character"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
)

// Mitya (7.2, Electro catalyst).
//
// Talent values come from the datamine. Frames were measured from the user's own 60fps recordings
// (see new-characters/미탸_발레리_프레임_측정.md). The Steady core interval and the Gradient Detonation beacon
// rate were measured on 2026-11-29; particles were measured the same day. The base beacon duration (before the 4th ascension passive) is still an ESTIMATE.

type coreState int

const (
	coreNone coreState = iota
	coreSteady
	coreOverload
)

type char struct {
	*tmpl.Character
	beacons      []int // expiry frames
	core         coreState
	coreSrc      int
	coreConsumed int // beacons consumed while the current core exists (C4)
	coreAtkSrc   int
	genUntil     int // Stellar Jubilee beacon generation end frame
	genSrc       int
	a1Stacks     []int
	a1Buff       []float64
	a4Buff       []float64
	c2Buff       []float64
}

func NewChar(s *core.Core, w *character.CharWrapper, _ info.CharacterProfile) error {
	c := char{}
	c.Character = tmpl.NewWithWrapper(s, w)

	c.EnergyMax = 60
	c.NormalHitNum = normalHitNum
	c.SkillCon = 3
	c.NormalCon = 5 // C5: Normal Attack +3 (kit text); C3: Skill +3
	c.coreSrc = -1
	c.genSrc = -1

	w.Character = &c
	return nil
}

func (c *char) Init() error {
	c.stellarInit()
	c.a1Init()
	c.a4Init()
	c.c1Init()
	c.c2Init()
	c.c6Init()
	return nil
}

func (c *char) Condition(fields []string) (any, error) {
	switch fields[0] {
	case "beacons":
		return c.beaconCount(), nil
	case "core":
		return int(c.core), nil
	case "overload":
		return c.core == coreOverload, nil
	case "steady":
		return c.core == coreSteady, nil
	case "can_switch":
		return c.canSwitchCore(), nil
	case "beacon_cap":
		return c.beaconCap(), nil
	default:
		return c.Character.Condition(fields)
	}
}

// ActionReady: skill[change=1] (tap again to switch the core state) works while the cooldown runs.
func (c *char) ActionReady(a action.Action, p map[string]int) (bool, action.Failure) {
	// A late switch (window closed between the condition check and the press) is a no-op, never a wait for
	// the 18s cooldown.
	if a == action.ActionSkill && p["change"] > 0 {
		return true, action.NoFailure
	}
	return c.Character.ActionReady(a, p)
}

func (c *char) ActionStam(a action.Action, p map[string]int) float64 {
	if a == action.ActionCharge && c.detonationReady() {
		return 0
	}
	return c.Character.ActionStam(a, p)
}
