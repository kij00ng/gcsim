// Package fitstats records, during one sim iteration, what the genshin-dps site needs to fit
// main stats and substats without re-running the sim for every crit split or ER level.
//
// Crit: every hit on an enemy is recorded as damage before crit, grouped by the hit's crit
// rate and crit damage. Substats and the circlet are always-on flat stats, so changing them
// shifts every hit's CR/CD by the same amount; Expected() recomputes the expected damage for
// any such shift without another sim. Exceptions (see docs/site/crit-exceptions.md in
// gcsim-main) are kept apart:
//   - weak-point hits always crit: only CD matters
//   - transformative reaction damage, and hits whose snapshot has neither CR nor CD
//     (not a character snapshot): character crit stats do not apply
//   - lunar charged / lunar crystallize / stellar swirl roll crit per contributor and
//     weight the sorted results: recorded per event and enumerated exactly
//
// Energy: per burst, the raw particle energy (before ER) and flat energy received since
// the previous burst, so the ER needed for each burst can be computed for any ER. Meant to
// be run with ignore_burst_energy=true, same idea as gcsim's opt_energy.
package fitstats

import (
	"math"
	"sort"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
)

// crit buckets are keyed by CR and CD rounded to this step; each bucket keeps exact sums
const bucketStep = 1e-3

// Bucket holds hits of one character with (nearly) the same CR and CD.
// D = Σ damage before crit, DCR = Σ d·cr, DCD = Σ d·cd, DCRCD = Σ d·cr·cd (cr before clamp).
type Bucket struct {
	D     float64 `json:"d"`
	DCR   float64 `json:"dcr"`
	DCD   float64 `json:"dcd"`
	DCRCD float64 `json:"dcrcd"`
}

type CharCrit struct {
	Buckets []Bucket `json:"b"`
	// weak-point hits: Σ d and Σ d·cd
	WeakD   float64 `json:"wd"`
	WeakDCD float64 `json:"wdcd"`
	// damage that character crit stats do not change, as expected value
	Fixed float64 `json:"f"`
	// damage actually dealt (rolled crits), for checks
	Dealt float64 `json:"dealt"`
}

type Contrib struct {
	Char int     `json:"i"`
	D    float64 `json:"d"`
	CR   float64 `json:"cr"`
	CD   float64 `json:"cd"`
}

// LunarEvent is one hit of a per-contributor-crit reaction.
// Damage dealt = M × (X + Σ weights[k] × sorted contribution k).
type LunarEvent struct {
	Owner    int       `json:"o"`
	M        float64   `json:"m"`
	X        float64   `json:"x"`
	Contribs []Contrib `json:"c"`
}

type Burst struct {
	Frame int     `json:"f"`
	Raw   float64 `json:"raw"`  // particle energy before ER since the previous burst
	Amt   float64 `json:"amt"`  // the same particle energy with the ER the character had at the time
	Flat  float64 `json:"flat"` // flat energy since the previous burst
	Cost  float64 `json:"cost"`
	Pre   float64 `json:"pre"` // energy just before the drain
}

type CharEnergy struct {
	Start  float64 `json:"e0"`
	Max    float64 `json:"max"`
	ER     float64 `json:"er"` // ER at frame 0
	Bursts []Burst `json:"bursts"`
	// raw/flat received after the last burst
	TailRaw  float64 `json:"traw"`
	TailAmt  float64 `json:"tamt"`
	TailFlat float64 `json:"tflat"`
}

type Result struct {
	Frames  int          `json:"dur"`
	Crit    []CharCrit   `json:"crit"`
	Weights []float64    `json:"w"`
	Lunar   []LunarEvent `json:"lunar"`
	Energy  []CharEnergy `json:"energy"`
	// lunar final hits whose own snapshot had CD != 0 (a damage mod added CD); the
	// per-contributor formula does not model this
	LunarOdd int `json:"lunarOdd"`
}

type Collector struct {
	core    *core.Core
	res     Result
	buckets []map[[2]int64]*Bucket
}

// New subscribes the collector to a core. Call after simulation.New (characters set up).
func New(c *core.Core) *Collector {
	n := len(c.Player.Chars())
	col := &Collector{core: c}
	col.res.Crit = make([]CharCrit, n)
	col.res.Energy = make([]CharEnergy, n)
	col.buckets = make([]map[[2]int64]*Bucket, n)
	for i, ch := range c.Player.Chars() {
		col.buckets[i] = map[[2]int64]*Bucket{}
		col.res.Energy[i] = CharEnergy{Start: ch.Energy, Max: ch.EnergyMax, ER: ch.Stat(attributes.ER)}
	}
	c.Events.Subscribe(event.OnEnemyDamage, col.onDamage, "fitstats-dmg")
	c.Events.Subscribe(event.OnEnergyChange, col.onEnergy, "fitstats-energy")
	c.Events.Subscribe(event.OnEnergyBurst, col.onBurst, "fitstats-burst")
	return col
}

func (col *Collector) onDamage(args ...any) {
	target := args[0].(info.Target)
	if target.Type() != info.TargettableEnemy {
		return
	}
	atk := args[1].(*info.AttackEvent)
	dmg := args[2].(float64)
	crit := args[3].(bool)
	i := atk.Info.ActorIndex
	if i < 0 || i >= len(col.res.Crit) {
		return
	}
	cc := &col.res.Crit[i]
	cc.Dealt += dmg

	cd := atk.Snapshot.Stats[attributes.CD]
	cr := atk.PreClampCR
	pre := dmg
	if crit && 1+cd > 0 {
		pre /= 1 + cd
	}
	tag := atk.Info.AttackTag

	switch {
	case atk.Info.CritContribs != nil:
		set := atk.Info.CritContribs
		if col.res.Weights == nil {
			col.res.Weights = set.Weights
		}
		f := atk.Info.FlatDmg
		if f <= 0 {
			cc.Fixed += dmg
			return
		}
		if cd != 0 {
			col.res.LunarOdd++
		}
		ev := LunarEvent{Owner: i, M: pre / f, X: f - set.Realized}
		for _, c := range set.Contribs {
			ev.Contribs = append(ev.Contribs, Contrib{Char: c.Char, D: c.Dmg, CR: c.CR, CD: c.CD})
		}
		col.res.Lunar = append(col.res.Lunar, ev)
	case tag.IsReaction() && !tag.IsDirect(), cr == 0 && cd == 0:
		cc.Fixed += pre * (1 + clamp01(cr)*cd)
	case atk.Info.HitWeakPoint:
		cc.WeakD += pre
		cc.WeakDCD += pre * cd
	default:
		k := [2]int64{int64(math.Round(cr / bucketStep)), int64(math.Round(cd / bucketStep))}
		b := col.buckets[i][k]
		if b == nil {
			b = &Bucket{}
			col.buckets[i][k] = b
		}
		b.D += pre
		b.DCR += pre * cr
		b.DCD += pre * cd
		b.DCRCD += pre * cr * cd
	}
}

func (col *Collector) onEnergy(args ...any) {
	ch := args[0].(*character.CharWrapper)
	pre := args[1].(float64)
	amount := args[2].(float64)
	isParticle := args[4].(bool)
	e := &col.res.Energy[ch.Index()]
	if isParticle {
		if er := ch.Stat(attributes.ER); er > 0 {
			e.TailRaw += amount / er
			e.TailAmt += amount
		}
		return
	}
	if amount < 0 {
		e.TailFlat -= min(-amount, pre)
	} else {
		e.TailFlat += amount
	}
}

func (col *Collector) onBurst(args ...any) {
	ch := args[0].(*character.CharWrapper)
	pre := args[1].(float64)
	cost := args[2].(float64)
	e := &col.res.Energy[ch.Index()]
	e.Bursts = append(e.Bursts, Burst{Frame: col.core.F, Raw: e.TailRaw, Amt: e.TailAmt, Flat: e.TailFlat, Cost: cost, Pre: pre})
	e.TailRaw, e.TailAmt, e.TailFlat = 0, 0, 0
}

// Result returns the recorded data. Call after the sim finished.
func (col *Collector) Result() *Result {
	col.res.Frames = col.core.F
	for i, m := range col.buckets {
		keys := make([][2]int64, 0, len(m))
		for k := range m {
			keys = append(keys, k)
		}
		sort.Slice(keys, func(a, b int) bool {
			if keys[a][0] != keys[b][0] {
				return keys[a][0] < keys[b][0]
			}
			return keys[a][1] < keys[b][1]
		})
		col.res.Crit[i].Buckets = col.res.Crit[i].Buckets[:0]
		for _, k := range keys {
			col.res.Crit[i].Buckets = append(col.res.Crit[i].Buckets, *m[k])
		}
	}
	return &col.res
}

func clamp01(x float64) float64 { return max(0, min(1, x)) }

// Expected returns each character's expected damage when character k's CR and CD are
// shifted by dcr[k] and dcd[k] (nil means no shift). Lunar events are credited to the
// owner of the final hit, like the sim does.
func (r *Result) Expected(dcr, dcd []float64) []float64 {
	n := len(r.Crit)
	get := func(s []float64, k int) float64 {
		if k < len(s) {
			return s[k]
		}
		return 0
	}
	out := make([]float64, n)
	for k, cc := range r.Crit {
		a, b := get(dcr, k), get(dcd, k)
		sum := cc.Fixed + cc.WeakD + cc.WeakDCD + b*cc.WeakD
		for _, bk := range cc.Buckets {
			if bk.D == 0 {
				continue
			}
			lo := bk.DCR/bk.D + a
			if lo >= 0 && lo <= 1 {
				// Σ d(1 + (cr+a)(cd+b)) without clamping
				sum += bk.D + bk.DCRCD + b*bk.DCR + a*bk.DCD + a*b*bk.D
			} else {
				// clamped: the bucket's CR spread is under bucketStep, so use its mean CR
				sum += bk.D + clamp01(lo)*(bk.DCD+b*bk.D)
			}
		}
		out[k] = sum
	}
	for _, ev := range r.Lunar {
		out[ev.Owner] += ev.M * (ev.X + lunarExpected(ev.Contribs, r.Weights, func(c Contrib) (float64, float64) {
			return clamp01(c.CR + get(dcr, c.Char)), c.CD + get(dcd, c.Char)
		}))
	}
	return out
}

// lunarExpected enumerates every crit outcome of the contributors (at most 2^4) and
// returns the expected weighted sum, sorting each outcome by damage like the engine.
func lunarExpected(cs []Contrib, w []float64, stat func(Contrib) (float64, float64)) float64 {
	n := len(cs)
	if n == 0 {
		return 0
	}
	p := make([]float64, n)
	d := make([]float64, n)
	for k, c := range cs {
		cr, cd := stat(c)
		p[k] = cr
		d[k] = c.D * (1 + cd)
	}
	vals := make([]float64, n)
	total := 0.0
	for mask := 0; mask < 1<<n; mask++ {
		prob := 1.0
		for k := range n {
			if mask&(1<<k) != 0 {
				prob *= p[k]
				vals[k] = d[k]
			} else {
				prob *= 1 - p[k]
				vals[k] = cs[k].D
			}
		}
		if prob == 0 {
			continue
		}
		sorted := append([]float64(nil), vals...)
		sort.Sort(sort.Reverse(sort.Float64Slice(sorted)))
		s := 0.0
		for k, v := range sorted {
			if k < len(w) {
				s += v * w[k]
			}
		}
		total += prob * s
	}
	return total
}
