package hymnofthemaelstrom

import (
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

// Rondo of Slumber
// Increases Healing Bonus by 4%.
// When performing healing, the equipping character gains the "Vatsamonga's Vatic Vintage" effect, which
// increases Max HP by 4% as well as increases the currently active party member's ATK by 0.4% for every 1,000
// Max HP the equipping character has over 40,000. A maximum of 8% ATK can be gained in this way. This effect
// lasts 10s, max 3 stacks.
// When a nearby party member triggers a Frozen or Stellar Swirl reaction, the aforementioned Max HP and ATK
// boosts will be further increased by 75% for the next 5s.
// The aforementioned effects can still trigger even when the equipping character is not on the field.
//
// Assumptions (not stated in the description): the 3 stacks share one 10s duration that refreshes on every
// heal, and at most one stack is gained per frame (a party-wide heal emits one event per target). The ATK
// value is computed from the equipping character's Max HP when a stack is gained.
type Weapon struct {
	Index     int
	stacks    int
	lastStack int
	atk       float64 // ATK% per stack for the active character
}

const (
	buffKey   = "hymn-maelstrom"
	boostKey  = "hymn-maelstrom-boost"
	duration  = 10 * 60
	boostDur  = 5 * 60
	maxStacks = 3
)

func (w *Weapon) SetIndex(idx int) { w.Index = idx }
func (w *Weapon) Init() error      { return nil }

func NewWeapon(c *core.Core, char *character.CharWrapper, p info.WeaponProfile) (info.Weapon, error) {
	w := &Weapon{lastStack: -1}
	r := float64(p.Refine)
	heal := 0.03 + 0.01*r
	hpPerStack := 0.03 + 0.01*r
	atkPer1k := 0.003 + 0.001*r
	atkCap := 0.06 + 0.02*r

	mHeal := make([]float64, attributes.EndStatType)
	mHeal[attributes.Heal] = heal
	char.AddStatMod(character.StatMod{
		Base:         modifier.NewBase("hymn-maelstrom-heal", -1),
		AffectedStat: attributes.Heal,
		Amount: func() []float64 {
			return mHeal
		},
	})

	boost := func() float64 {
		if char.StatusIsActive(boostKey) {
			return 1.75
		}
		return 1
	}

	mHP := make([]float64, attributes.EndStatType)
	char.AddStatMod(character.StatMod{
		Base:         modifier.NewBase(buffKey+"-hp", -1),
		AffectedStat: attributes.HPP,
		Amount: func() []float64 {
			if !char.StatusIsActive(buffKey) {
				return nil
			}
			mHP[attributes.HPP] = hpPerStack * float64(w.stacks) * boost()
			return mHP
		},
	})

	atkKey := buffKey + "-atk-" + char.Base.Key.String()
	addATK := func() {
		for _, x := range c.Player.Chars() {
			this := x
			mATK := make([]float64, attributes.EndStatType)
			this.AddStatMod(character.StatMod{
				Base:         modifier.NewBase(atkKey, duration),
				AffectedStat: attributes.ATKP,
				Extra:        true,
				Amount: func() []float64 {
					if !char.StatusIsActive(buffKey) || c.Player.Active() != this.Index() {
						return nil
					}
					mATK[attributes.ATKP] = w.atk * float64(w.stacks) * boost()
					return mATK
				},
			})
		}
	}

	c.Events.Subscribe(event.OnHeal, func(args ...any) {
		src := args[0].(*info.HealInfo)
		if src.Caller != char.Index() {
			return
		}
		if w.lastStack == c.F {
			return
		}
		w.lastStack = c.F
		if !char.StatusIsActive(buffKey) {
			w.stacks = 0
		}
		if w.stacks < maxStacks {
			w.stacks++
		}
		char.AddStatus(buffKey, duration, true)
		over := max(char.MaxHP()-40000, 0)
		w.atk = min(over/1000*atkPer1k, atkCap)
		addATK()
	}, "hymn-maelstrom-heal-"+char.Base.Key.String())

	onBoost := func(args ...any) {
		char.AddStatus(boostKey, boostDur, true)
	}
	c.Events.Subscribe(event.OnFrozen, onBoost, "hymn-maelstrom-frozen-"+char.Base.Key.String())
	c.Events.Subscribe(event.OnStellarSwirl, onBoost, "hymn-maelstrom-stellarswirl-"+char.Base.Key.String())

	return w, nil
}
