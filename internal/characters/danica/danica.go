package danica

import (
	"errors"

	tmpl "github.com/genshinsim/gcsim/internal/template/character"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/core/player/shield"
)

// Danica (7.3, 5-star Electro claymore).
//
// Talent values come from the 7.3 datamine. Frames, the Will to Cleanse cap and gains, how long the Attendant
// Forms last, particles and hitboxes are ESTIMATES (no frame data or ability configs were published yet).
//
// Model:
//   - Storm Anchor (E, 25s, not refreshed by a recast) follows the active character. Off-field: the active
//     character's Electro/Cryo hits trigger a coordinated attack (1.5s ICD) and fill Will to Cleanse.
//     On-field: Normal Attacks become the 4-hit Storm Anchor string (Electro), no Charged Attack.
//   - Full Will: swapping Danica in triggers Will to Protect (Royal Guard form, Royal Aegis shield, 16s CD);
//     pressing E on-field uses Will to Purge (Cleaner form).
//   - Royal Guard lasts until the Aegis ends (estimate 20s) or Danica enters Cleaner; Cleaner lasts until she
//     leaves the field.

type form int

const (
	formNone form = iota
	formGuard
	formCleaner
)

const (
	anchorKey     = "danica-storm-anchor"
	guardKey      = "danica-royal-guard"
	burstBuffKey  = "danica-rite"
	willMax       = 100.0 // ESTIMATE
	willOtherHit  = 20.0  // ESTIMATE: per Electro/Cryo hit of another active character
	willOtherICD  = 30    // ESTIMATE: 0.5s
	willOwnHit    = 20.0  // ESTIMATE: per Storm Anchor Normal Attack hit
	willOtherKey  = "danica-will-icd"
	guardDur      = 20 * 60 // ESTIMATE
	protectCDKey  = "danica-protect-cd"
	protectCD     = 16 * 60
	coordICDKey   = "danica-anchor-coord-icd"
	coordICD      = 90
	anchorDur     = 25 * 60
	stellarLabel  = " (Stellar-Conduct)"
	shredInterval = 30
)

type char struct {
	*tmpl.Character
	will        float64
	form        form
	purgeStacks int // A4 stacks gained from Will to Purge in the current Cleaner form
	anchorSrc   int
	chorus      []int // C2 Raise a Chorus stacks per party member
	c1Mult      float64
	aegis       *shield.Tmpl
}

func NewChar(s *core.Core, w *character.CharWrapper, _ info.CharacterProfile) error {
	c := char{}
	c.Character = tmpl.NewWithWrapper(s, w)
	c.EnergyMax = 60
	c.NormalHitNum = normalHitNum
	c.BurstCon = 3
	c.SkillCon = 5
	c.anchorSrc = -1
	w.Character = &c
	return nil
}

func (c *char) Init() error {
	c.chorus = make([]int, len(c.Core.Player.Chars()))
	c.c1Mult = 1
	if c.Base.Cons >= 1 {
		c.c1Mult = 2.2 // used for Cleaner; Royal Guard uses 2 (see burst.go)
	}
	c.stellarInit()
	c.anchorHooks()
	c.swapHooks()
	c.a1Init()
	c.a4Init()
	c.c2Init()
	c.c4Init()
	c.c6Init()
	return nil
}

func (c *char) anchorActive() bool { return c.StatusIsActive(anchorKey) }

func (c *char) addWill(v float64) {
	if !c.anchorActive() {
		return
	}
	c.will = min(c.will+v, willMax)
}

func (c *char) willFull() bool { return c.will >= willMax-1e-9 }

func (c *char) Condition(fields []string) (any, error) {
	switch fields[0] {
	case "will":
		return c.will, nil
	case "anchor":
		return c.anchorActive(), nil
	case "form":
		return int(c.form), nil
	case "cleaner":
		return c.form == formCleaner, nil
	case "guard":
		return c.form == formGuard, nil
	case "purge":
		return c.anchorActive() && c.willFull(), nil
	default:
		return c.Character.Condition(fields)
	}
}

// Will to Purge can be used whenever Will is full, even while Scouring Anchor is on cooldown.
func (c *char) ActionReady(a action.Action, p map[string]int) (bool, action.Failure) {
	if a == action.ActionSkill && c.anchorActive() && c.willFull() {
		return true, action.NoFailure
	}
	return c.Character.ActionReady(a, p)
}

func (c *char) NextQueueItemIsValid(k keys.Char, a action.Action, p map[string]int) error {
	if k == c.Base.Key && (a == action.ActionCharge || a == action.ActionLowPlunge || a == action.ActionHighPlunge) && c.anchorActive() {
		return errors.New("danica cannot use charged or plunging attacks while the Storm Anchor is out")
	}
	return c.Character.NextQueueItemIsValid(k, a, p)
}
