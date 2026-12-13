package enemy

import (
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

// avgHPThreshold is the max HP at or above which an enemy is treated as never
// losing a meaningful share of its HP during the sim (e.g. hp=999999999).
const avgHPThreshold = 1e8

// HPCondAvg reports whether enemy-HP-threshold effects should use an average
// uptime instead of the enemy's live HP ratio. That is the case when the enemy
// HP never moves through the fight: duration mode (no enemy HP at all) or an
// effectively infinite-HP enemy.
func HPCondAvg(c *core.Core, t info.Target) bool {
	if !c.Combat.DamageMode {
		return true
	}
	e, ok := t.(*Enemy)
	return ok && e.MaxHP() >= avgHPThreshold
}

// HPCond returns the share of an enemy-HP-threshold effect that applies to t:
// 1 or 0 from the live HP ratio, or, when HPCondAvg holds, the share of the
// fight the condition would hold if the enemy's HP fell evenly from full to
// zero (below x → x, above x → 1-x).
func HPCond(c *core.Core, t info.Target, x float64, below bool) float64 {
	e, ok := t.(*Enemy)
	if !ok {
		return 0
	}
	if HPCondAvg(c, t) {
		if below {
			return x
		}
		return 1 - x
	}
	r := e.HP() / e.MaxHP()
	if below == (r < x) {
		return 1
	}
	return 0
}

// HPCondMod returns full when f is 1, nil when f is 0, and otherwise scaled
// filled with full*f (scaled must be a slice the caller owns, reused per call).
func HPCondMod(full, scaled []float64, f float64) []float64 {
	switch f {
	case 0:
		return nil
	case 1:
		return full
	}
	for i := range scaled {
		scaled[i] = full[i] * f
	}
	return scaled
}

// NewHPCondScratch allocates a scratch stat slice for HPCondMod.
func NewHPCondScratch() []float64 { return make([]float64, attributes.EndStatType) }
