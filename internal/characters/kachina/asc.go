package kachina

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	playercharacter "github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const a1Key = "kachina-a1-geo-buff"

// A1: when the active party member triggers a Nightsoul Burst, Kachina (only) gains Geo DMG Bonus for 12s.
func (c *char) initA1() {
	if c.Base.Ascension < 1 {
		return
	}

	m := make([]float64, attributes.EndStatType)
	m[attributes.GeoP] = a1[0]
	c.Core.Events.Subscribe(event.OnNightsoulBurst, func(_ ...any) {
		c.AddStatMod(playercharacter.StatMod{
			Base:         modifier.NewBaseWithHitlag(a1Key, int(a1[1]*60)),
			AffectedStat: attributes.GeoP,
			Amount: func() []float64 {
				return m
			},
		})
	}, a1Key)
}
