package blazinglionfang

import (
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

// Song of Our Covenant
// After being off-field for at least 5s, gain Revitalizing Spark: ATK +20%. Switching on-field in combat deals
// AoE DMG equal to 280% ATK (once every 14s). The Spark is canceled after being on-field for more than 10s.
//
// Assumptions: the AoE is Physical and hits around the player; the sim is always "in combat"; characters that
// start off-field have been off-field since frame 0.
type Weapon struct {
	Index  int
	outF   int // frame the wearer last left the field (-1 while on field)
	inF    int // frame the wearer last entered the field
	sparks bool
}

const (
	offNeed = 5 * 60
	onLimit = 10 * 60
	icdKey  = "lionfang-icd"
)

func (w *Weapon) SetIndex(idx int) { w.Index = idx }
func (w *Weapon) Init() error      { return nil }

func NewWeapon(c *core.Core, char *character.CharWrapper, p info.WeaponProfile) (info.Weapon, error) {
	w := &Weapon{outF: 0, inF: -1}
	r := float64(p.Refine)
	atk := 0.15 + 0.05*r
	mult := 2.1 + 0.7*r
	key := char.Base.Key.String()

	active := func() bool {
		if c.Player.Active() == char.Index() {
			return w.sparks && c.F-w.inF <= onLimit
		}
		return w.outF >= 0 && c.F-w.outF >= offNeed
	}
	m := make([]float64, attributes.EndStatType)
	m[attributes.ATKP] = atk
	char.AddStatMod(character.StatMod{
		Base:         modifier.NewBase("lionfang-spark", -1),
		AffectedStat: attributes.ATKP,
		Amount: func() []float64 {
			if !active() {
				return nil
			}
			return m
		},
	})
	c.Events.Subscribe(event.OnCharacterSwap, func(args ...any) {
		prev := args[0].(int)
		next := args[1].(int)
		if prev == char.Index() {
			w.outF = c.F
			w.sparks = false
			return
		}
		if next != char.Index() {
			return
		}
		w.sparks = w.outF >= 0 && c.F-w.outF >= offNeed
		w.inF = c.F
		w.outF = -1
		if !w.sparks || char.StatusIsActive(icdKey) {
			return
		}
		char.AddStatus(icdKey, 14*60, true)
		ai := info.AttackInfo{
			ActorIndex: char.Index(),
			Abil:       "Blazing Lionfang",
			AttackTag:  attacks.AttackTagWeaponSkill,
			ICDTag:     attacks.ICDTagNone,
			ICDGroup:   attacks.ICDGroupDefault,
			StrikeType: attacks.StrikeTypeDefault,
			Element:    attributes.Physical,
			Mult:       mult,
		}
		c.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Combat.Player(), nil, 4), 0, 1)
	}, "lionfang-swap-"+key)
	c.Events.Subscribe(event.OnInitialize, func(...any) {
		if c.Player.Active() == char.Index() {
			w.outF = -1
			w.inF = 0
		}
	}, "lionfang-init-"+key)
	return w, nil
}
