package valeriy

import (
	tmpl "github.com/genshinsim/gcsim/internal/template/character"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/reactable"
)

// Valeriy (7.2, 4-star Electro sword).
//
// Talent values come from the datamine. Frames were measured from the user's own 60fps recordings
// (see new-characters/미탸_발레리_프레임_측정.md). The burst slam and Thunderburst Shell timing were measured on
// 2026-11-29 (shells fall at slightly irregular times; modeled as the average). Particles measured 2026-11-29.

const (
	momentumMax     = 100.0
	momentumSkill   = 40.0
	mortarThreshold = 40.0
)

type char struct {
	*tmpl.Character
	momentum      float64
	usedFirstE    bool
	directive     int // Offensive Directive stacks left
	directiveEnd  int
	directiveUsed float64 // momentum consumed by the mortar that granted the stacks (A4)
	shellUntil    int
	a1Gained      float64
}

func NewChar(s *core.Core, w *character.CharWrapper, p info.CharacterProfile) error {
	c := char{}
	c.Character = tmpl.NewWithWrapper(s, w)

	c.EnergyMax = 60
	c.NormalHitNum = normalHitNum
	c.NormalCon = 3 // C3: Normal Attack +3 (kit text)
	c.SkillCon = 5  // C5: Skill +3

	w.Character = &c
	if v, ok := p.Params["momentum"]; ok {
		c.momentum = float64(v)
	}
	return nil
}

func (c *char) Init() error {
	c.directiveInit()
	c.a1Init()
	c.c6Init()
	return nil
}

func (c *char) momentumCap() float64 {
	if c.Base.Cons >= 4 {
		return momentumMax + 30
	}
	return momentumMax
}

func (c *char) addMomentum(src string, amt float64) {
	if c.Base.Cons >= 4 {
		amt *= 1.3
	}
	c.momentum = min(c.momentum+amt, c.momentumCap())
	c.Core.Log.NewEvent("valeriy impact momentum", glog.LogCharacterEvent, c.Index()).
		Write("src", src).
		Write("amt", amt).
		Write("momentum", c.momentum)
}

func (c *char) radiance() bool { return c.StatusIsActive(reactable.PolestarFieldKey) }

func (c *char) Condition(fields []string) (any, error) {
	switch fields[0] {
	case "momentum":
		return c.momentum, nil
	case "mortar_ready":
		return c.momentum >= mortarThreshold, nil
	case "directive":
		if c.Core.F > c.directiveEnd {
			return 0, nil
		}
		return c.directive, nil
	default:
		return c.Character.Condition(fields)
	}
}

// NextQueueItemIsValid: Charged Attacks (including the mortar, whose Momentum may still be arriving when the
// action is queued) can be used without a Normal Attack first.
func (c *char) NextQueueItemIsValid(k keys.Char, a action.Action, p map[string]int) error {
	if a == action.ActionCharge {
		return nil
	}
	return c.Character.NextQueueItemIsValid(k, a, p)
}

func (c *char) ActionStam(a action.Action, p map[string]int) float64 {
	if a == action.ActionCharge {
		if c.momentum >= mortarThreshold {
			return 0
		}
		return 20
	}
	return c.Character.ActionStam(a, p)
}
