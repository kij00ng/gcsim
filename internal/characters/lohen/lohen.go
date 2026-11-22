package lohen

import (
	tmpl "github.com/genshinsim/gcsim/internal/template/character"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
)

// Lohen (6.6, Cryo polearm).
//
// Mechanics (Joy/Will to Win gains, thresholds, particle rule) come from the datamined ability config.
// Frames are ESTIMATES: the Masterstroke N1C loop, Etched Into Bone and Soul and burst timings were
// measured from a 60fps YouTube combo video (xxAT6ZHhd-U); normal-state frames are rough guesses.

const (
	masterKey      = "lohen-masterstroke"
	masterDur      = 13 * 60
	interestKey    = "lohen-interest"
	interestICDKey = "lohen-interest-icd"
	joyMax         = 100.0
	joyPerHit      = 17.0
	willMaxBase    = 100.0
)

type char struct {
	*tmpl.Character
	joy       float64
	will      float64
	raidCount int
	raidMax   int
	willICD   [3]int // success, fail, A1 extra
	a4Buff    []float64
	c2Buff    []float64
}

func NewChar(s *core.Core, w *character.CharWrapper, p info.CharacterProfile) error {
	c := char{}
	c.Character = tmpl.NewWithWrapper(s, w)

	c.EnergyMax = 60
	c.NormalHitNum = normalHitNum
	c.SkillCon = 3
	c.BurstCon = 5

	w.Character = &c

	hex, ok := p.Params["hexerei"]
	if !ok {
		hex = 1
	}
	c.IsHexerei = hex != 0

	return nil
}

func (c *char) Init() error {
	c.willInit()
	c.particleInit()
	c.onExitField()
	c.a4Init()
	c.c2Init()
	return nil
}

func (c *char) willMax() float64 {
	if c.Base.Cons >= 1 {
		return willMaxBase * 3
	}
	return willMaxBase
}

// skillLvl applies the "Joy of Interest" passive (+1 skill level for its duration).
func (c *char) skillLvl() int {
	lvl := c.TalentLvlSkill()
	if c.StatusIsActive(interestKey) && lvl < 14 {
		lvl++
	}
	return lvl
}

func (c *char) inMasterstroke() bool { return c.StatusIsActive(masterKey) }

func (c *char) addJoy(amt float64) {
	if !c.inMasterstroke() || c.raidCount >= c.raidMax {
		return
	}
	c.joy = min(c.joy+amt, joyMax)
}

func (c *char) Condition(fields []string) (any, error) {
	switch fields[0] {
	case "masterstroke":
		return c.inMasterstroke(), nil
	case "joy":
		return c.joy, nil
	case "will":
		return c.will, nil
	case "raid_ready":
		return c.inMasterstroke() && c.joy >= joyMax && c.raidCount < c.raidMax, nil
	case "raids_left":
		if !c.inMasterstroke() {
			return 0, nil
		}
		return c.raidMax - c.raidCount, nil
	default:
		return c.Character.Condition(fields)
	}
}

func (c *char) ActionReady(a action.Action, p map[string]int) (bool, action.Failure) {
	if a == action.ActionSkill && c.inMasterstroke() {
		if c.joy >= joyMax && c.raidCount < c.raidMax {
			return true, action.NoFailure
		}
		return false, action.SkillCD
	}
	return c.Character.ActionReady(a, p)
}

func (c *char) onExitField() {
	c.Core.Events.Subscribe(event.OnCharacterSwap, func(args ...any) {
		prev := args[0].(int)
		if prev != c.Index() || !c.inMasterstroke() {
			return
		}
		c.DeleteStatus(masterKey)
		c.Core.Log.NewEvent("masterstroke ends (swapped out)", glog.LogCharacterEvent, c.Index())
	}, keys.Lohen.String()+"-exit")
}

// ActionStam: Charged Attacks cost 10 Stamina in Masterstroke instead of 25.
func (c *char) ActionStam(a action.Action, p map[string]int) float64 {
	if a == action.ActionCharge && c.inMasterstroke() {
		return 10
	}
	return c.Character.ActionStam(a, p)
}
