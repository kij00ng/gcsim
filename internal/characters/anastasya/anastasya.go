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
// Talent values and ICD groups come from the 7.3 datamine. Frames, hitlag and the Seal gauge follow the KQM edition
// of gcsim (github.com/KQM-git/kqmsim, AGPL-3.0) and the in-game re-measurement in
// github.com/Florian-Audouard/kqmsim/pull/6, checked against 60 fps release footage (youtu.be/x3xNgzYw0mU with
// controller overlay, youtu.be/PWAZefUmFuM). The Hold E and Honor Burst hits and the N5 Seal timing are
// read from that footage.
//
// Model:
//   - Tap E: Blessing of Love + Palestar Crown (20s, 2 Cryo hits every 2s around the active character's target).
//     Hold E (hold=1): Blessing of Honor (15s, ends when she leaves the field): Normal Attacks become the 5-hit
//     Blessed Spear string.
//   - Q with Love: pauses the Crown for 20s, party Stellar Glimmer DMG up, the Crown adds a Stellar-Conduct hit.
//     If Anastasya leaves the field during it she is Sealed (cannot be switched in); when the Seal ends, switching
//     her in casts Palestar Edict: Triumph by itself.
//   - Q with Honor: pauses Honor for 14s and Seals the other party members; when the Seal ends each of them allows
//     one Palestar Edict: Doom (E, up to 3, each stronger than the last).
//   - Seal gauge: 100 (Love) / 120 (Honor), -1 every 12 frames. Love: -2 per Stellar Glimmer hit on an opponent.
//     Honor: -10/20/20/30/30 per Blessed Spear attack 1-5, whether it hits or not.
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
	accoladeKey   = "anastasya-accolades"
	triumphDur    = 20 * 60
)

type char struct {
	*tmpl.Character
	bless      blessing
	crownSrc   int
	sealGauge  float64 // > 0 while someone is Sealed
	sealSelf   bool    // the running Seal is Anastasya's own (Love)
	sealSrc    int
	loveToSeal bool               // leaving the field Seals her (once per To the New World)
	sealEnd    [info.MaxChars]int // frame each member's last Seal ended (-1 = never)
	triumphF   int
	doomsReady int
	doomStage  int
	c6AllUnits bool // C6 Honor hit: counts the Accolades of every member
}

func NewChar(s *core.Core, w *character.CharWrapper, _ info.CharacterProfile) error {
	c := char{}
	c.Character = tmpl.NewWithWrapper(s, w)
	c.EnergyMax = 50
	c.NormalHitNum = normalHitNum
	c.BurstCon = 3
	c.SkillCon = 5
	c.crownSrc = -1
	c.sealSrc = -1
	c.triumphF = -1
	for i := range c.sealEnd {
		c.sealEnd[i] = -1
	}
	w.Character = &c
	return nil
}

func (c *char) Init() error {
	c.stellarInit()
	c.sealInit()
	c.a1Init()
	c.a4Init()
	c.c2Init()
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
		return c.doomsReady, nil
	case "sealed":
		return c.sealGauge > 0 && !c.sealSelf, nil
	case "selfsealed":
		return c.sealGauge > 0 && c.sealSelf, nil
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

func (c *char) AnimationStartDelay(k info.AnimationDelayKey) int {
	if k == info.AnimationXingqiuN0StartDelay {
		return 17
	}
	return c.Character.AnimationStartDelay(k)
}
