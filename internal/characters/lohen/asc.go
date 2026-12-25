package lohen

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	a4Key      = "lohen-a4"
	a4Dur      = 8 * 60
	hexKey     = "lohen-hexerei"
	hexDur     = 6 * 60
	hexDmg     = 0.40
	hexWillPct = 0.5
)

// A1 (Will to Win from >= 3000% Base ATK hits) is in will.go.

// A4: while in Masterstroke, when another party member triggers a Cryo-related reaction, that character
// and Lohen gain 15% ATK for 8s.
func (c *char) a4Init() {
	if c.Base.Ascension < 4 {
		return
	}
	c.a4Buff = make([]float64, attributes.EndStatType)
	c.a4Buff[attributes.ATKP] = 0.15
	cb := func(args ...any) {
		if !c.inMasterstroke() {
			return
		}
		atk, ok := args[1].(*info.AttackEvent)
		if !ok || atk.Info.ActorIndex == c.Index() {
			return
		}
		for _, x := range []*character.CharWrapper{c.Core.Player.ByIndex(atk.Info.ActorIndex), c.Core.Player.ByIndex(c.Index())} {
			x.AddStatMod(character.StatMod{
				Base:         modifier.NewBaseWithHitlag(a4Key, a4Dur),
				AffectedStat: attributes.ATKP,
				Amount:       func() []float64 { return c.a4Buff },
			})
		}
	}
	for _, e := range []event.Event{event.OnSuperconduct, event.OnMelt, event.OnFrozen, event.OnSwirlCryo,
		event.OnCrystallizeCryo, event.OnStellarSwirl, event.OnStellarConduct} {
		c.Core.Events.Subscribe(e, cb, "lohen-a4")
	}
}

// Hexerei: Secret Rite. With 2+ Hexerei party members, when Etched Into Bone and Soul hits or the burst is
// unleashed with Will to Win at >= 50% of max, Lohen's NA/CA DMG +40% for 6s.
func (c *char) hexereiOnSpend(willUsed float64) {
	if !c.IsHexerei || c.Core.Player.GetHexereiCount() < 2 {
		return
	}
	if willUsed < hexWillPct*c.willMax() {
		return
	}
	m := make([]float64, attributes.EndStatType)
	m[attributes.DmgP] = hexDmg
	c.AddAttackMod(character.AttackMod{
		Base: modifier.NewBaseWithHitlag(hexKey, hexDur),
		Amount: func(atk *info.AttackEvent, _ info.Target) []float64 {
			switch atk.Info.AttackTag {
			case attacks.AttackTagNormal, attacks.AttackTagExtra:
				return m
			}
			return nil
		},
	})
}
