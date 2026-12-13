package braveheart

import (
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

type Set struct {
	Index int
	Count int
}

func (s *Set) SetIndex(idx int) { s.Index = idx }
func (s *Set) GetCount() int    { return s.Count }
func (s *Set) Init() error      { return nil }

func NewSet(c *core.Core, char *character.CharWrapper, count int, param map[string]int) (info.Set, error) {
	s := Set{Count: count}

	// 2 Piece: ATK +18%
	if count >= 2 {
		m := make([]float64, attributes.EndStatType)
		m[attributes.ATKP] = 0.18
		char.AddStatMod(character.StatMod{
			Base:         modifier.NewBase("braveheart-2pc", -1),
			AffectedStat: attributes.ATKP,
			Amount: func() []float64 {
				return m
			},
		})
	}
	// 4 Piece: Increases DMG by 30% against opponents with more than 50% HP.
	if count < 4 {
		return &s, nil
	}

	m := make([]float64, attributes.EndStatType)
	m[attributes.DmgP] = 0.30
	scaled := enemy.NewHPCondScratch()
	char.AddAttackMod(character.AttackMod{
		Base: modifier.NewBase("braveheart-4pc", -1),
		Amount: func(_ *info.AttackEvent, t info.Target) []float64 {
			// without a fight-long enemy HP, counts as active for the 50% of the fight above 50% HP
			return enemy.HPCondMod(m, scaled, enemy.HPCond(c, t, 0.5, false))
		},
	})

	return &s, nil
}
