package wolf

import (
	"fmt"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

// avgUptime is the share of the fight the under-30%-HP party buff is assumed to be active when the
// sim cannot reach that HP (no enemy HP, or the site's 999,999,999 HP used to run a rotation to its
// end): the enemy is under 30% HP for about the last 30% of a kill, and the 30s cooldown allows about
// one 12s proc per two rotation cycles in that window, so the buff is on for about 15% of the time.
// Its average value is applied for the whole fight, which gives the same expected damage because
// damage scales linearly with ATK.
const avgUptime = 0.15

type Weapon struct {
	Index int
	c     *core.Core
	bonus []float64
	avg   bool
}

func (w *Weapon) SetIndex(idx int) { w.Index = idx }

func (w *Weapon) Init() error {
	avg := !w.c.Flags.DamageMode
	if !avg {
		for _, t := range w.c.Combat.Enemies() {
			if e, ok := t.(*enemy.Enemy); ok && e.MaxHP() >= 1e8 {
				avg = true
			}
		}
	}
	if !avg {
		return nil
	}
	w.avg = true
	m := make([]float64, attributes.EndStatType)
	m[attributes.ATKP] = w.bonus[attributes.ATKP] * avgUptime
	for _, ch := range w.c.Player.Chars() {
		// same key for every wearer: the proc buff does not stack between two Wolf's Gravestones
		ch.AddStatMod(character.StatMod{
			Base:         modifier.NewBase("wolf-proc-avg", -1),
			AffectedStat: attributes.NoStat,
			Amount: func() []float64 {
				return m
			},
		})
	}
	return nil
}

func NewWeapon(c *core.Core, char *character.CharWrapper, p info.WeaponProfile) (info.Weapon, error) {
	// Increases ATK by 20%. On hit, attacks against opponents with less than 30%
	// HP increase all party members' ATK by 40% for 12s. Can only occur once
	// every 30s.
	r := p.Refine

	// under hp increase
	bonus := make([]float64, attributes.EndStatType)
	bonus[attributes.ATKP] = 0.3 + 0.1*float64(r)
	w := &Weapon{c: c, bonus: bonus}

	// flat atk% increase
	val := make([]float64, attributes.EndStatType)
	val[attributes.ATKP] = 0.15 + 0.05*float64(r)
	char.AddStatMod(character.StatMod{
		Base:         modifier.NewBase("wolf-flat", -1),
		AffectedStat: attributes.NoStat,
		Amount: func() []float64 {
			return val
		},
	})

	const icdKey = "wolf-gravestone-icd"

	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		if !c.Flags.DamageMode || w.avg {
			return
		}

		atk := args[1].(*info.AttackEvent)
		t, ok := args[0].(*enemy.Enemy)
		if !ok {
			return
		}
		if atk.Info.ActorIndex != char.Index() {
			return
		}
		if c.Player.Active() != char.Index() {
			return
		}
		if char.StatusIsActive(icdKey) {
			return
		}

		if t.HP()/t.MaxHP() > 0.3 {
			return
		}
		char.AddStatus(icdKey, 1800, true)

		for _, char := range c.Player.Chars() {
			char.AddStatMod(character.StatMod{
				Base:         modifier.NewBaseWithHitlag("wolf-proc", 720),
				AffectedStat: attributes.NoStat,
				Amount: func() []float64 {
					return bonus
				},
			})
		}
	}, fmt.Sprintf("wolf-%v", char.Base.Key.String()))
	return w, nil
}
