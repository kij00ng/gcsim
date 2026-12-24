package silverdawn

import (
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

// White Star Overture
// After using an Elemental Skill or Burst, gain White Crown's Bequest for 6s: ATK +40% and Stellar Glimmer
// (Stellar-Conduct/Stellar Swirl) reaction CRIT DMG +40%. Triggering a Stellar Glimmer reaction or dealing
// Stellar Glimmer reaction DMG while it is active extends it by 3s (once per 0.1s, up to 8 times per instance).
// Triggering/dealing Stellar Glimmer also restores 10 Energy, once every 18s. Works off-field.
type Weapon struct {
	Index   int
	extends int
}

const (
	buffKey    = "silverdawn-bequest"
	extICDKey  = "silverdawn-extend-icd"
	energyICD  = "silverdawn-energy-icd"
	buffDur    = 6 * 60
	extendBy   = 3 * 60
	maxExtends = 8
)

func (w *Weapon) SetIndex(idx int) { w.Index = idx }
func (w *Weapon) Init() error      { return nil }

func NewWeapon(c *core.Core, char *character.CharWrapper, p info.WeaponProfile) (info.Weapon, error) {
	w := &Weapon{}
	r := float64(p.Refine)
	atk := 0.28 + 0.12*r
	cd := 0.28 + 0.12*r
	energy := 9.5 + 0.5*r
	key := char.Base.Key.String()

	mATK := make([]float64, attributes.EndStatType)
	mATK[attributes.ATKP] = atk
	char.AddStatMod(character.StatMod{
		Base:         modifier.NewBase(buffKey+"-atk", -1),
		AffectedStat: attributes.ATKP,
		Amount: func() []float64 {
			if !char.StatusIsActive(buffKey) {
				return nil
			}
			return mATK
		},
	})
	mCD := make([]float64, attributes.EndStatType)
	mCD[attributes.CD] = cd
	char.AddAttackMod(character.AttackMod{
		Base: modifier.NewBase(buffKey+"-cd", -1),
		Amount: func(atk *info.AttackEvent, _ info.Target) []float64 {
			if !char.StatusIsActive(buffKey) || !atk.Info.AttackTag.IsStellar() {
				return nil
			}
			return mCD
		},
	})
	c.Events.Subscribe(event.OnSpecialReactionContrib, func(args ...any) {
		ae := args[1].(*info.AttackEvent)
		if ae.Info.ActorIndex != char.Index() || ae.Info.AttackTag != attacks.AttackTagReactionStellarSwirl {
			return
		}
		if char.StatusIsActive(buffKey) {
			ae.Snapshot.Stats[attributes.CD] += cd
		}
	}, "silverdawn-ssw-"+key)

	gain := func(...any) {
		if c.Player.Active() != char.Index() {
			return
		}
		char.AddStatus(buffKey, buffDur, true)
		w.extends = 0
	}
	c.Events.Subscribe(event.OnSkill, gain, "silverdawn-skill-"+key)
	c.Events.Subscribe(event.OnBurst, gain, "silverdawn-burst-"+key)

	glimmer := func() {
		if !char.StatusIsActive(energyICD) {
			char.AddStatus(energyICD, 18*60, true)
			char.AddEnergy("silverdawn", energy)
		}
		if !char.StatusIsActive(buffKey) || char.StatusIsActive(extICDKey) || w.extends >= maxExtends {
			return
		}
		char.AddStatus(extICDKey, 6, true)
		w.extends++
		char.ExtendStatus(buffKey, extendBy)
	}
	onReact := func(args ...any) {
		ae, ok := args[1].(*info.AttackEvent)
		if !ok || ae.Info.ActorIndex != char.Index() {
			return
		}
		glimmer()
	}
	c.Events.Subscribe(event.OnStellarConduct, onReact, "silverdawn-ssc-"+key)
	c.Events.Subscribe(event.OnStellarSwirl, onReact, "silverdawn-sswr-"+key)
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		ae := args[1].(*info.AttackEvent)
		if ae.Info.ActorIndex != char.Index() || !ae.Info.AttackTag.IsStellar() {
			return
		}
		glimmer()
	}, "silverdawn-dmg-"+key)
	return w, nil
}
