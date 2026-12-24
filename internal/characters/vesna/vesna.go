package vesna

import (
	tmpl "github.com/genshinsim/gcsim/internal/template/character"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/reactable"
)

// Vesna (7.1, Anemo sword).
//
// Sword Essence values (E +60, Q +30, max 90, 30 per Windborne Sword) and the Lv3 use cap come from the
// datamined ability config. A Charged Attack restores 15 (2 Wind Pinions), measured from the essence pips.
// Skill, sword, Charged Attack and burst frames were measured on 2026-12-03 from a 60fps guide video
// (YouTube fgOjt-_BLPw: the essence pips on the skill icon mark each sword cast) and checked against a 290k
// C0R1 rotation (YouTube 8p3kbMzzzxU: 13.0s on field per 19.6s cycle). Normal Attacks and dash/jump/swap
// cancels are still ESTIMATES. Rotation: E -> Sword Lv1 -> Lv2 -> Q -> Lv3 -> 2CA -> Lv3 -> 2CA -> Lv3.

const (
	armedKey      = "vesna-armed-for-action"
	armedDur      = 15 * 60
	essenceMax    = 90.0
	essenceCost   = 30.0
	essenceSkill  = 60.0
	essenceBurst  = 30.0
	essencePinion = 7.5 // a Charged Attack summons 2 pinions = 15 essence; see pinionCB
)

type char struct {
	*tmpl.Character
	essence   float64
	armedSrc  int
	swordUses int
	lv3Uses   int
	lv3Max    int
	c1Free    bool
	disc      []int // expiry frames of Disciplinary Action stacks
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
	c.armedSrc = -1

	w.Character = &c
	return nil
}

func (c *char) Init() error {
	c.stellarInit()
	c.onExitField()
	c.a4Init()
	c.c1Init()
	c.c2Init()
	c.c6Init()
	return nil
}

func (c *char) armed() bool { return c.StatusIsActive(armedKey) }

func (c *char) radiance() bool { return c.StatusIsActive(reactable.RadianceSwirlKey) }

func (c *char) addEssence(src string, amt float64) {
	c.essence = max(min(c.essence+amt, essenceMax), 0)
	c.Core.Log.NewEvent("vesna sword essence", glog.LogCharacterEvent, c.Index()).
		Write("src", src).
		Write("amt", amt).
		Write("essence", c.essence)
}

func (c *char) exitArmed(src int) {
	if c.armedSrc != src {
		return
	}
	c.armedSrc = -1
	c.DeleteStatus(armedKey)
	c.essence = 0
	c.Core.Log.NewEvent("vesna exits armed for action", glog.LogCharacterEvent, c.Index())
}

func (c *char) swordReady() bool {
	if !c.armed() || c.lv3Uses >= c.lv3Max {
		return false
	}
	return c.essence >= essenceCost || (c.swordUses >= 2 && c.c1Free)
}

func (c *char) Condition(fields []string) (any, error) {
	switch fields[0] {
	case "armed":
		return c.armed(), nil
	case "essence":
		return c.essence, nil
	case "sword_ready":
		return c.swordReady(), nil
	case "sword_level":
		return min(c.swordUses+1, 3), nil
	case "lv3_left":
		if !c.armed() {
			return 0, nil
		}
		return c.lv3Max - c.lv3Uses, nil
	case "discipline":
		return c.discStacks(), nil
	case "radiance":
		return c.radiance(), nil
	default:
		return c.Character.Condition(fields)
	}
}

func (c *char) ActionReady(a action.Action, p map[string]int) (bool, action.Failure) {
	if a == action.ActionSkill && c.armed() {
		if c.swordReady() {
			return true, action.NoFailure
		}
		return false, action.SkillCD
	}
	return c.Character.ActionReady(a, p)
}

func (c *char) ActionStam(a action.Action, p map[string]int) float64 {
	if a == action.ActionCharge {
		return 20
	}
	return c.Character.ActionStam(a, p)
}

// onExitField: leaving the field ends Armed for Action and clears Disciplinary Action.
func (c *char) onExitField() {
	c.Core.Events.Subscribe(event.OnCharacterSwap, func(args ...any) {
		if args[0].(int) != c.Index() {
			return
		}
		c.exitArmed(c.armedSrc)
		c.disc = c.disc[:0]
	}, keys.Vesna.String()+"-exit")
}

// stellarInit: Stellar Jubilee. Cryo Swirl becomes Stellar Swirl, and Stellar Swirl Base DMG is increased by
// 0.7% per 100 of Vesna's ATK (max 14%). Not applied when Odette (same bonus) is in the party.
func (c *char) stellarInit() {
	c.Core.Flags.Custom[reactable.StellarSwirlEnableKey] = 1
	for _, x := range c.Core.Player.Chars() {
		if x.Base.Key == keys.Odette {
			return
		}
	}
	bonus := func() float64 { return min(c.TotalAtk()/100*0.007, 0.14) }
	c.Core.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		atk := args[1].(*info.AttackEvent)
		if atk.Info.AttackTag != attacksDirectSSw {
			return
		}
		atk.Info.BaseDmgBonus += bonus()
	}, "vesna-stellar-base")
	c.Core.Events.Subscribe(event.OnSpecialReactionContrib, func(args ...any) {
		atk := args[1].(*info.AttackEvent)
		if atk.Info.AttackTag != attacksReactSSw {
			return
		}
		atk.Info.BaseDmgBonus += bonus()
	}, "vesna-stellar-base-reaction")
}

// a4 stat buffer helper
func newStats() []float64 { return make([]float64, attributes.EndStatType) }

// NextQueueItemIsValid: Vesna's Charged Attack (a stomp) can be used without a Normal Attack first.
func (c *char) NextQueueItemIsValid(k keys.Char, a action.Action, p map[string]int) error {
	if a == action.ActionCharge {
		return nil
	}
	return c.Character.NextQueueItemIsValid(k, a, p)
}
