package anastasya

import (
	"errors"

	tmpl "github.com/genshinsim/gcsim/internal/template/character"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
)

// Anastasya (7.3, 5-star Cryo bow).
//
// Talent values come from the 7.3 datamine. Frames, particles, hitboxes and the Sealed mechanic are ESTIMATES
// (no frame data or ability configs were published yet).
//
// Model:
//   - Tap E: Blessing of Love + Palestar Crown (20s, 2 Cryo hits every 2s around the active character's target).
//     Hold E (hold=1): Blessing of Honor (15s): Normal Attacks become the 5-hit Blessed Spear string.
//   - Q with Love: pauses the Crown for 20s, party Stellar Glimmer DMG up, the Crown adds a Stellar-Conduct hit.
//     If Anastasya leaves the field during it she is Sealed until it ends; then E becomes Palestar Edict: Triumph.
//   - Q with Honor: pauses Honor for 14s and Seals the other party members for 14s; then E becomes Palestar
//     Edict: Doom.
//   - Radiance: Stellar-Conduct inside a Polestar Field, Stellar Swirl for 8s after a Stellar Swirl. Hits that
//     become "Stellar Glimmer" use the Stellar-Conduct value in a Polestar Field, otherwise the Stellar Swirl one.

type blessing int

const (
	blessNone blessing = iota
	blessLove
	blessHonor
)

const (
	loveKey       = "anastasya-love"
	honorKey      = "anastasya-honor"
	crownKey      = "anastasya-crown"
	loveBurstKey  = "anastasya-new-world"
	honorBurstKey = "anastasya-evernight"
	triumphKey    = "anastasya-triumph-ready"
	doomKey       = "anastasya-doom-ready"
	accoladeKey   = "anastasya-accolades"
	unsealDur     = 10 * 60 // ESTIMATE: how long the Unsealing skill stays usable
)

type char struct {
	*tmpl.Character
	bless          blessing
	crownSrc       int
	selfSealed     bool
	selfSealEnd    int // frame the self-Seal ended (-1 = never)
	othersSealEnd  int // frame the Honor Seal ends/ended (-1 = never)
	othersSealFrom int
	a1             a1State
}

func NewChar(s *core.Core, w *character.CharWrapper, _ info.CharacterProfile) error {
	c := char{}
	c.Character = tmpl.NewWithWrapper(s, w)
	c.EnergyMax = 50
	c.NormalHitNum = normalHitNum
	c.BurstCon = 3
	c.SkillCon = 5
	c.crownSrc = -1
	c.selfSealEnd = -1
	c.othersSealEnd = -1
	w.Character = &c
	return nil
}

func (c *char) Init() error {
	c.stellarInit()
	c.swapHooks()
	c.a1Init()
	c.a4Init()
	c.c2Init()
	c.c6Init()
	return nil
}

func (c *char) honor() bool { return c.bless == blessHonor && c.StatusIsActive(honorKey) }

func (c *char) Condition(fields []string) (any, error) {
	switch fields[0] {
	case "love":
		return c.bless == blessLove && c.StatusIsActive(crownKey), nil
	case "honor":
		return c.honor(), nil
	case "crown":
		return c.StatusIsActive(crownKey), nil
	case "triumph":
		return c.StatusIsActive(triumphKey), nil
	case "doom":
		return c.StatusIsActive(doomKey), nil
	case "sealed":
		return c.othersSealed(), nil
	default:
		return c.Character.Condition(fields)
	}
}

func (c *char) NextQueueItemIsValid(k keys.Char, a action.Action, p map[string]int) error {
	if k == c.Base.Key && a == action.ActionAim && c.honor() {
		return errors.New("anastasya cannot aim while holding the Blessing of Honor")
	}
	return c.Character.NextQueueItemIsValid(k, a, p)
}
