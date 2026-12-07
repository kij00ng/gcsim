package fitstats_test

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/genshinsim/gcsim/pkg/fitstats"
	_ "github.com/genshinsim/gcsim/pkg/simulation" // registers characters, weapons and sets
)

// sample averages n fixed-seed iterations: expected and dealt damage per second per
// character, with the CR/CD shifts given to Expected.
func sample(t *testing.T, cfg string, n int, dcr, dcd []float64) (exp, dealt []float64, last *fitstats.Result) {
	t.Helper()
	p, err := fitstats.Parse(cfg)
	if err != nil {
		t.Fatal(err)
	}
	for s := range n {
		r, _, err := p.Run(int64(1000 + s))
		if err != nil {
			t.Fatal(err)
		}
		if exp == nil {
			exp, dealt = make([]float64, len(r.Crit)), make([]float64, len(r.Crit))
		}
		sec := float64(r.Frames) / 60 * float64(n)
		for i, v := range r.Expected(dcr, dcd) {
			exp[i] += v / sec
			dealt[i] += r.Crit[i].Dealt / sec
		}
		last = r
	}
	return exp, dealt, last
}

func sum(x []float64) (s float64) {
	for _, v := range x {
		s += v
	}
	return s
}

func configs(t *testing.T) map[string]string {
	t.Helper()
	out := map[string]string{}
	dirs := []string{"testdata"}
	if d := os.Getenv("FITSTATS_CFG"); d != "" { // extra configs for a local check
		dirs = append(dirs, d)
	}
	for _, d := range dirs {
		files, _ := filepath.Glob(filepath.Join(d, "*.txt"))
		for _, f := range files {
			b, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			out[strings.TrimSuffix(filepath.Base(f), ".txt")] = string(b)
		}
	}
	return out
}

const (
	iters      = 200
	shiftIters = 20 // formula and real runs share seeds, so few are enough
)

// With no shift, the expected damage must average out to the damage actually dealt.
func TestExpectedMatchesDealt(t *testing.T) {
	for name, cfg := range configs(t) {
		t.Run(name, func(t *testing.T) {
			exp, dealt, last := sample(t, cfg, iters, nil, nil)
			d := sum(exp)/sum(dealt) - 1
			t.Logf("expected %.0f dealt %.0f (%+.2f%%) per char %.0f / %.0f; buckets %d, lunar %d, odd %d",
				sum(exp), sum(dealt), d*100, exp, dealt, len(last.Crit[0].Buckets), len(last.Lunar), last.LunarOdd)
			if math.Abs(d) > 0.01 {
				t.Errorf("expected damage off by %.2f%%", d*100)
			}
		})
	}
}

// Shifting one character's crit in the formula must match really giving them that crit.
func TestShiftMatchesRealStats(t *testing.T) {
	shifts := [][2]float64{{0.1324, -0.2648}, {-0.1324, 0.2648}, {0.311, -0.622}}
	for name, cfg := range configs(t) {
		p, err := fitstats.Parse(cfg)
		if err != nil {
			t.Fatal(err)
		}
		for i, key := range p.Chars() {
			for _, s := range shifts {
				t.Run(fmt.Sprintf("%v/%v/cr%+.2f", name, key, s[0]), func(t *testing.T) {
					dcr, dcd := make([]float64, 4), make([]float64, 4)
					dcr[i], dcd[i] = s[0], s[1]
					pred, _, _ := sample(t, cfg, shiftIters, dcr, dcd)
					real, _, _ := sample(t, cfg+fmt.Sprintf("\n%v add stats cr=%v cd=%v;\n", key, s[0], s[1]), shiftIters, nil, nil)
					base, _, _ := sample(t, cfg, shiftIters, nil, nil)
					d := sum(pred)/sum(real) - 1
					t.Logf("base %.0f predicted %.0f real %.0f (%+.2f%%)", sum(base), sum(pred), sum(real), d*100)
					if math.Abs(d) > 0.005 {
						t.Errorf("prediction off by %.2f%%", d*100)
					}
				})
			}
		}
	}
}
