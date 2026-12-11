package fitstats

import (
	"math"

	"github.com/genshinsim/gcsim/pkg/core/action"
)

var waitIdx = map[string]int{
	action.SkillCD.String():             0,
	action.BurstCD.String():             1,
	action.InsufficientEnergy.String():  2,
	action.InsufficientStamina.String(): 3,
}

// Merged averages several fixed-seed iterations of one config into what the site's fit needs.
// All damage is in DPS. Kept small because it crosses from the wasm worker as JSON.
type Merged struct {
	N      int            `json:"n"`
	DPS    float64        `json:"dps"` // mean of dealt damage (rolled crits)
	Exp    float64        `json:"exp"` // mean of expected damage: same value, much less noise
	SE     float64        `json:"se"`  // standard error of Exp
	Per    []float64      `json:"per"` // expected, per character
	Sec    float64        `json:"sec"` // mean length in seconds
	Crit   []MergedCrit   `json:"crit"`
	W      []float64      `json:"w"` // contributor weights
	Lunar  [][]float64    `json:"lunar"`
	Energy []MergedEnergy `json:"energy"`
	Wait   [][4]float64   `json:"wait"` // per character: mean seconds waited on skill cd, burst cd, energy, stamina
}

type MergedCrit struct {
	B [][4]float64 `json:"b"` // Bucket as [d, d·cr, d·cd, d·cr·cd]
	W [2]float64   `json:"w"` // weak point [d, d·cd]
	F float64      `json:"f"`
}

// Lunar rows: [owner, x, char, d, cr, cd, char, d, cr, cd, ...]; x and d already include M.

type MergedEnergy struct {
	Start  float64        `json:"e0"`
	Max    float64        `json:"max"`
	ER     float64        `json:"er"`
	Bursts float64        `json:"bursts"` // mean burst count
	Runs   [][][4]float64 `json:"runs"`   // per iteration, per burst: [amt, raw, flat, cost]
}

// RunMerged runs the config once per seed and merges the results.
func (p *Program) RunMerged(seeds []int64) (*Merged, error) {
	n := len(p.cfg.Characters)
	out := &Merged{N: len(seeds), Per: make([]float64, n), Crit: make([]MergedCrit, n), Energy: make([]MergedEnergy, n), Lunar: [][]float64{}, Wait: make([][4]float64, n)}
	buckets := make([]map[[2]int64]*[4]float64, n)
	for i := range buckets {
		buckets[i] = map[[2]int64]*[4]float64{}
	}
	var sq float64
	for _, seed := range seeds {
		r, st, err := p.Run(seed)
		if err != nil {
			return nil, err
		}
		if r.Frames == 0 {
			continue
		}
		k := 60 / float64(r.Frames) / float64(len(seeds))
		out.Sec += float64(r.Frames) / 60 / float64(len(seeds))
		tot := 0.0
		for i, v := range r.Expected(nil, nil) {
			out.Per[i] += v * k
			tot += v * k
			c := &r.Crit[i]
			out.DPS += c.Dealt * k
			out.Crit[i].F += c.Fixed * k
			out.Crit[i].W[0] += c.WeakD * k
			out.Crit[i].W[1] += c.WeakDCD * k
			for _, b := range c.Buckets {
				if b.D == 0 {
					continue
				}
				key := [2]int64{int64(math.Round(b.DCR / b.D / bucketStep)), int64(math.Round(b.DCD / b.D / bucketStep))}
				m := buckets[i][key]
				if m == nil {
					m = &[4]float64{}
					buckets[i][key] = m
				}
				m[0] += b.D * k
				m[1] += b.DCR * k
				m[2] += b.DCD * k
				m[3] += b.DCRCD * k
			}
		}
		out.Exp += tot
		v := tot * float64(len(seeds))
		sq += v * v
		if r.Weights != nil {
			out.W = r.Weights
		}
		for _, ev := range r.Lunar {
			row := []float64{float64(ev.Owner), round6(ev.X * ev.M * k)}
			for _, c := range ev.Contribs {
				row = append(row, float64(c.Char), round6(c.D*ev.M*k), round6(c.CR), round6(c.CD))
			}
			out.Lunar = append(out.Lunar, row)
		}
		for i := range st.Characters {
			for _, f := range st.Characters[i].FailedActions {
				if q, ok := waitIdx[f.Reason]; ok {
					out.Wait[i][q] += float64(f.End-f.Start) / 60 / float64(len(seeds))
				}
			}
		}
		for i, e := range r.Energy {
			m := &out.Energy[i]
			m.Start, m.Max, m.ER = e.Start, e.Max, e.ER
			m.Bursts += float64(len(e.Bursts)) / float64(len(seeds))
			run := make([][4]float64, len(e.Bursts))
			for j, b := range e.Bursts {
				run[j] = [4]float64{round6(b.Amt), round6(b.Raw), round6(b.Flat), b.Cost}
			}
			m.Runs = append(m.Runs, run)
		}
	}
	for i := range buckets {
		out.Crit[i].B = make([][4]float64, 0, len(buckets[i]))
		for _, m := range buckets[i] {
			out.Crit[i].B = append(out.Crit[i].B, *m)
		}
	}
	if nn := float64(len(seeds)); nn > 1 {
		if v := sq/nn - out.Exp*out.Exp; v > 0 {
			out.SE = math.Sqrt(v / (nn - 1))
		}
	}
	return out, nil
}

func round6(x float64) float64 { return math.Round(x*1e6) / 1e6 }
