package common

import (
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
)

// TrueMoon tracks the element-specific special Charged Attack the Traveler unlocks in
// Song of the Welkin Moon: Act VIII - True Moon. Every element works the same way:
//   - party actions grant stacks (the trigger differs per element)
//   - a Charged Attack at enough stacks consumes all of them and becomes the special Charged Attack
//   - the special Charged Attack can be unleashed once every 15s
//
// Cryo keeps its own implementation (Freezing Ice also needs the Elemental Skill to be active).
type TrueMoon struct {
	Enabled bool
	Stacks  int
	Max     int
	Need    int
	name    string
	core    *core.Core
	char    *character.CharWrapper
}

const (
	TrueMoonCDKey = "traveler-special-ca-cd"
	trueMoonCD    = 15 * 60
)

func TrueMoonEnabled(p info.CharacterProfile) bool {
	v, ok := p.Params[TrueMoonParam]
	return !ok || v > 0
}

func NewTrueMoon(c *core.Core, w *character.CharWrapper, p info.CharacterProfile, name string, need, maxStacks int) *TrueMoon {
	return &TrueMoon{
		Enabled: TrueMoonEnabled(p),
		Max:     maxStacks,
		Need:    need,
		name:    name,
		core:    c,
		char:    w,
	}
}

// OnCD reports whether the special Charged Attack was used in the last 15s.
func (t *TrueMoon) OnCD() bool {
	return t.char.StatusIsActive(TrueMoonCDKey)
}

func (t *TrueMoon) Add(n int) {
	if !t.Enabled || n <= 0 || t.Stacks >= t.Max {
		return
	}
	t.Stacks = min(t.Stacks+n, t.Max)
	t.core.Log.NewEvent(t.name+" stack gained", glog.LogCharacterEvent, t.char.Index()).
		Write("stacks", t.Stacks)
}

// Consume is called when a Charged Attack starts. If the special Charged Attack is ready it consumes
// all stacks, starts the 15s cooldown and returns the number of stacks consumed; otherwise it returns 0.
func (t *TrueMoon) Consume(firstHitmark int) int {
	if !t.Enabled || t.Stacks < t.Need || t.OnCD() {
		return 0
	}
	n := t.Stacks
	t.Stacks = 0
	// same as Freezing Ice: the cooldown starts on hitmark but is checked when the Charged Attack starts
	t.char.AddStatus(TrueMoonCDKey, trueMoonCD+firstHitmark, true)
	t.core.Log.NewEvent(t.name+" special charged attack", glog.LogCharacterEvent, t.char.Index()).
		Write("consumed", n)
	return n
}

// EnhanceCA turns a Charged Attack hit into a special Charged Attack hit: the hit deals ele DMG with
// extra% ATK added. Hitbox and hitlag follow Charged Attack: Freezing Ice.
func EnhanceCA(c *core.Core, ai *info.AttackInfo, ap *info.AttackPattern, ele attributes.Element, extra float64, abil string) {
	ai.Element = ele
	ai.IgnoreInfusion = true
	ai.ICDTag = attacks.ICDTagTravelerEnhancedCA
	ai.Mult += extra
	ai.Abil += " (" + abil + ")"

	ai.HitlagHaltFrames = 0.05 * 60
	ai.HitlagFactor = 0.05
	ai.CanBeDefenseHalted = true

	*ap = combat.NewCircleHitOnTarget(c.Combat.Player(), info.Point{Y: 1}, 3.2)
}

// ExtraCAHit is an additional hit of a special Charged Attack that counts as Charged Attack DMG
// (e.g. the Electro lightning strike or the Dendro Vinecores).
func ExtraCAHit(w *character.CharWrapper, abil string, ele attributes.Element, mult float64) info.AttackInfo {
	return info.AttackInfo{
		ActorIndex: w.Index(),
		Abil:       abil,
		AttackTag:  attacks.AttackTagExtra,
		ICDTag:     attacks.ICDTagNone,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    ele,
		Durability: 25,
		Mult:       mult,
	}
}
