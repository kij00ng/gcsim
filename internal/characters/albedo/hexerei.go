package albedo

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

// Witch's Eve Rite: Book of Blinding Light (Hexerei: Secret Rite, needs 2+ Hexerei in the party).
// Source: datamined kit text, gi.gachabase.net 7.2.54.
//   - When Albedo hits an opponent with his Elemental Skill within 20s of using it, a Silver Isotoma appears near
//     the opponent for 10s (max 2). With no Solar Isotoma on the field, a Silver Isotoma generates Transient
//     Blossoms just like a Solar Isotoma.
//   - After creating a Solar Isotoma: party Normal/Charged/Plunging/Skill/Burst DMG +4% per 1,000 DEF (max 12%), 20s.
//   - After generating a Silver Isotoma: Hexerei party members get the same +10% per 1,000 DEF (max 30%), 20s.
const (
	silverDur     = 10 * 60
	silverWindow  = 20 * 60
	solarBuffKey  = "albedo-hex-solar"
	silverBuffKey = "albedo-hex-silver"
	hexBuffDur    = 20 * 60
)

func (c *char) hexActive() bool {
	return c.IsHexerei && c.Core.Player.GetHexereiCount() >= 2
}

func (c *char) silverCount() int {
	live := c.silvers[:0]
	for _, e := range c.silvers {
		if e > c.Core.F {
			live = append(live, e)
		}
	}
	c.silvers = live
	return len(c.silvers)
}

// silverCB: a skill hit within 20s of using the skill creates a Silver Isotoma.
func (c *char) silverCB(a info.AttackCB) {
	if a.Target.Type() != info.TargettableEnemy || !c.hexActive() || c.Core.F-c.lastSkillF > silverWindow {
		return
	}
	if c.silverCount() >= 2 {
		c.silvers = c.silvers[1:] // the oldest one is replaced
	}
	c.silvers = append(c.silvers, c.Core.F+silverDur)
	c.Core.Log.NewEvent("albedo generates silver isotoma", glog.LogCharacterEvent, c.Index()).Write("silver", len(c.silvers))
	c.hexBuff(silverBuffKey, 0.10, 0.30, true)
}

func hexTag(t attacks.AttackTag) bool {
	switch t {
	case attacks.AttackTagNormal, attacks.AttackTagExtra, attacks.AttackTagPlunge,
		attacks.AttackTagElementalArt, attacks.AttackTagElementalArtHold, attacks.AttackTagElementalBurst:
		return true
	}
	return false
}

// hexBuff: +per% DMG per 1,000 of Albedo's DEF (capped), 20s, for the party (or only Hexerei members).
func (c *char) hexBuff(key string, per, maxv float64, hexOnly bool) {
	m := make([]float64, attributes.EndStatType)
	for _, x := range c.Core.Player.Chars() {
		if hexOnly && !x.IsHexerei {
			continue
		}
		x.AddAttackMod(character.AttackMod{
			Base: modifier.NewBaseWithHitlag(key, hexBuffDur),
			Amount: func(atk *info.AttackEvent, _ info.Target) []float64 {
				if !hexTag(atk.Info.AttackTag) {
					return nil
				}
				m[attributes.DmgP] = min(per*c.TotalDef(false)/1000, maxv)
				return m
			},
		})
	}
}
