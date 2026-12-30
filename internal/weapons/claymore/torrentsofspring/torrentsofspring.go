package torrentsofspring

import (
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

// Wavebreaking Thunder
// ATK +16%. Electro hits on opponents grant Attendant's Measure for 15s: the active party member's
// Stellar-Conduct reaction DMG +20%. While it is active, the wearer's hits that trigger Stellar-Conduct or
// deal Stellar-Conduct reaction DMG enhance it: wearer ATK +16% more, active member Stellar-Conduct +20% more.
// Works off-field.
//
// Assumption: the enhancement lasts as long as the current Attendant's Measure (it is refreshed with it).
type Weapon struct {
	Index int
}

const (
	measureKey  = "torrents-measure"
	enhancedKey = "torrents-measure-enhanced"
	measureDur  = 15 * 60
)

func (w *Weapon) SetIndex(idx int) { w.Index = idx }
func (w *Weapon) Init() error      { return nil }

func NewWeapon(c *core.Core, char *character.CharWrapper, p info.WeaponProfile) (info.Weapon, error) {
	w := &Weapon{}
	r := float64(p.Refine)
	atk := 0.12 + 0.04*r
	ssc := 0.15 + 0.05*r
	key := char.Base.Key.String()

	mATK := make([]float64, attributes.EndStatType)
	char.AddStatMod(character.StatMod{
		Base:         modifier.NewBase("torrents-atk", -1),
		AffectedStat: attributes.ATKP,
		Amount: func() []float64 {
			mATK[attributes.ATKP] = atk
			if char.StatusIsActive(enhancedKey) {
				mATK[attributes.ATKP] += atk
			}
			return mATK
		},
	})
	// party-wide mods are added on init: characters in later slots are not in the party yet
	c.Events.Subscribe(event.OnInitialize, func(args ...any) {
		for _, x := range c.Player.Chars() {
			this := x
			this.AddReactBonusMod(character.ReactBonusMod{
				Base: modifier.NewBase("torrents-ssc-"+key, -1),
				Amount: func(ai info.AttackInfo) float64 {
					if ai.AttackTag != attacks.AttackTagDirectStellarConduct || c.Player.Active() != this.Index() {
						return 0
					}
					if !char.StatusIsActive(measureKey) {
						return 0
					}
					if char.StatusIsActive(enhancedKey) {
						return 2 * ssc
					}
					return ssc
				},
			})
		}
	}, "torrents-init-"+key)

	enhance := func() {
		if char.StatusIsActive(measureKey) {
			char.AddStatus(enhancedKey, char.StatusDuration(measureKey), true)
		}
	}
	c.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		ae := args[1].(*info.AttackEvent)
		if ae.Info.ActorIndex != char.Index() {
			return
		}
		if ae.Info.AttackTag == attacks.AttackTagDirectStellarConduct {
			enhance()
		}
		if ae.Info.Element != attributes.Electro {
			return
		}
		char.AddStatus(measureKey, measureDur, true)
		if char.StatusIsActive(enhancedKey) {
			char.AddStatus(enhancedKey, measureDur, true)
		}
	}, "torrents-hit-"+key)
	c.Events.Subscribe(event.OnStellarConduct, func(args ...any) {
		ae, ok := args[1].(*info.AttackEvent)
		if !ok || ae.Info.ActorIndex != char.Index() {
			return
		}
		enhance()
	}, "torrents-ssc-"+key)
	return w, nil
}
