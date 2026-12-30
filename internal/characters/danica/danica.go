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
// Talent values come from the 7.3 datamine. Frames and mechanics were read from release footage: a 60 fps C0 guide
// with an on-screen damage log (youtu.be/aLBahz6OIGo) and a kit showcase (youtu.be/z0fVNf2zIMM). Values marked
// ESTIMATE could not be seen there (Charged Attack, plunges, hitlag, some cancels). Rules the kit text leaves open come
// from the 7.3 ability config (Avatar_Danica_* in AnimeGameData).
//
// Model:
//   - Storm Anchor (E, 25s, not refreshed by a recast) follows the active character. Off-field: the active
//     character's Electro/Cryo hits trigger a coordinated attack (1.5s ICD) and give 50 Will to Cleanse.
//     On-field: Normal Attacks become the 4-hit Storm Anchor string (Electro, 25 Will each), no Charged Attack.
//     No Will comes from other characters' hits in Cleaner form, nor from her own hits in Royal Guard form.
//   - Full Will (100): swapping Danica in triggers Will to Protect (Royal Guard form, Royal Aegis shield, 16s CD,
//     refreshes the Anchor); pressing E on-field uses Will to Purge (Cleaner form).
//   - The first special skill fixes the form for as long as the Anchor lasts (no Royal Guard -> Cleaner at C0).
//   - Every Will to Purge removes one more hit from the front of the Normal Attack string (max 3). The 5th one
//     breaks the Anchor and ends the form.

type form int

const (
	formNone form = iota
	formGuard
	formCleaner
)

const (
	anchorKey     = "danica-storm-anchor"
	burstBuffKey  = "danica-rite"
	willMax       = 100.0
	willOtherHit  = 50.0 // per Electro/Cryo hit of another active character
	willOtherICD  = 6    // 0.1s
	willOwnHit    = 25.0 // per Storm Anchor Normal Attack
	willOtherKey  = "danica-will-icd"
	maxPurges     = 5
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
	will      float64
	form      form
	purges    int // Will to Purge uses in the current Cleaner form
	protectF  int // frame of the last Will to Protect
	anchorSrc int
	chorus    []int // C2 Raise a Chorus stacks per party member
	c1Mult    float64
	riteFill  bool // the Rite has not filled the Will yet
	entry     bool // C2: the next swap-in triggers Will to Protect
	aegis     *shield.Tmpl
}

func NewChar(s *core.Core, w *character.CharWrapper, _ info.CharacterProfile) error {
	c := char{}
	c.Character = tmpl.NewWithWrapper(s, w)
	c.EnergyMax = 60
	c.NormalHitNum = normalHitNum
	c.BurstCon = 3
	c.SkillCon = 5
	c.anchorSrc = -1
	c.protectF = -1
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
		return c.canPurge(), nil
	case "purges":
		return c.purges, nil
	case "edict":
		return c.edict(), nil
	default:
		return c.Character.Condition(fields)
	}
}

// canPurge: Will to Purge needs full Will and cannot be used in Royal Guard form.
func (c *char) canPurge() bool { return c.anchorActive() && c.willFull() && c.form != formGuard }

// Will to Purge can be used even while Scouring Anchor is on cooldown. Off-field the full Will is spent by the Will
// to Protect on entrance, so it is not ready there.
func (c *char) ActionReady(a action.Action, p map[string]int) (bool, action.Failure) {
	if c.protectF == c.Core.F {
		return false, action.SwapCD // the Will to Protect animation starts next frame (see protect)
	}
	if a == action.ActionSkill && (c.canPurge() || c.holdPurge(p)) && c.Core.Player.Active() == c.Index() {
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
