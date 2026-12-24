package epochaladvent

import (
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

// 4pc: Starsparks (max 2) are gained on Elemental Skill, Elemental Burst and Normal Attack. With at least 1,
// Cryo DMG gets +20% CRIT Rate, +20% more if it is Stellar Glimmer (Stellar-Conduct/Stellar Swirl) reaction DMG.
// 1 Starspark is lost every 3s while the wearer is on the field.
//
// Assumption: the 3s decay clock starts when the first Starspark is gained and runs while sparks remain;
// a tick that lands while the wearer is off-field does not remove a Starspark.
type Set struct {
	Index  int
	Count  int
	sparks int
	src    int
}

func (s *Set) SetIndex(idx int) { s.Index = idx }
func (s *Set) GetCount() int    { return s.Count }
func (s *Set) Init() error      { return nil }

const decay = 3 * 60

func NewSet(c *core.Core, char *character.CharWrapper, count int, param map[string]int) (info.Set, error) {
	s := Set{Count: count, src: -1}
	if count < 2 {
		return &s, nil
	}
	m := make([]float64, attributes.EndStatType)
	m[attributes.ATKP] = 0.18
	char.AddStatMod(character.StatMod{
		Base:         modifier.NewBase("epochal-advent-2pc", -1),
		AffectedStat: attributes.ATKP,
		Amount:       func() []float64 { return m },
	})
	if count < 4 {
		return &s, nil
	}

	var tick func(src int) func()
	tick = func(src int) func() {
		return func() {
			if s.src != src {
				return
			}
			if c.Player.Active() == char.Index() {
				s.sparks--
			}
			if s.sparks <= 0 {
				s.sparks = 0
				s.src = -1
				return
			}
			c.Tasks.Add(tick(src), decay)
		}
	}
	gain := func(...any) {
		if c.Player.Active() != char.Index() {
			return
		}
		s.sparks = min(s.sparks+1, 2)
		if s.src < 0 {
			s.src = c.F
			c.Tasks.Add(tick(s.src), decay)
		}
	}
	key := "epochal-advent-4pc-" + char.Base.Key.String()
	c.Events.Subscribe(event.OnSkill, gain, key+"-skill")
	c.Events.Subscribe(event.OnBurst, gain, key+"-burst")
	c.Events.Subscribe(event.OnAttack, gain, key+"-attack")

	crFor := func(ai *info.AttackInfo) float64 {
		if s.sparks <= 0 || ai.Element != attributes.Cryo {
			return 0
		}
		if ai.AttackTag.IsStellar() {
			return 0.4
		}
		return 0.2
	}
	mCR := make([]float64, attributes.EndStatType)
	char.AddAttackMod(character.AttackMod{
		Base: modifier.NewBase("epochal-advent-4pc", -1),
		Amount: func(atk *info.AttackEvent, _ info.Target) []float64 {
			v := crFor(&atk.Info)
			if v == 0 {
				return nil
			}
			mCR[attributes.CR] = v
			return mCR
		},
	})
	// Stellar Swirl reaction contributions are not attack-modded; add the CRIT Rate to this wearer's share.
	c.Events.Subscribe(event.OnSpecialReactionContrib, func(args ...any) {
		ae := args[1].(*info.AttackEvent)
		if ae.Info.ActorIndex != char.Index() || ae.Info.AttackTag != attacks.AttackTagReactionStellarSwirl {
			return
		}
		ae.Snapshot.Stats[attributes.CR] += crFor(&ae.Info)
	}, key+"-ssw")
	return &s, nil
}
