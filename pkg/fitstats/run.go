package fitstats

import (
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/gcs/ast"
	"github.com/genshinsim/gcsim/pkg/gcs/eval"
	"github.com/genshinsim/gcsim/pkg/simulation"
	"github.com/genshinsim/gcsim/pkg/simulator"
	"github.com/genshinsim/gcsim/pkg/stats"
)

// Program is a parsed config that can be run repeatedly with the collector attached.
type Program struct {
	cfg  *info.ActionList
	node ast.Node
}

func Parse(cfg string) (*Program, error) {
	file := ast.NewFile()
	simcfg, gcsl, err := simulator.Parse(file, cfg)
	if err != nil {
		return nil, err
	}
	simcfg.Settings.CollectStats = []string{"action"} // the fit reads its own collector; action is for Merged.Wait
	return &Program{cfg: simcfg, node: gcsl}, nil
}

// FromParsed wraps an already parsed config.
func FromParsed(cfg *info.ActionList, node ast.Node) *Program {
	return &Program{cfg: cfg, node: node}
}

// Chars returns the character keys in party order.
func (p *Program) Chars() []string {
	out := make([]string, len(p.cfg.Characters))
	for i := range p.cfg.Characters {
		out[i] = p.cfg.Characters[i].Base.Key.String()
	}
	return out
}

// Run simulates one iteration with the given seed.
func (p *Program) Run(seed int64) (*Result, *stats.Result, error) {
	cfg := p.cfg.Copy()
	c, err := simulation.NewCore(seed, false, cfg)
	if err != nil {
		return nil, nil, err
	}
	ev, err := eval.NewEvaluator(ast.NewFile(), p.node.Copy(), c)
	if err != nil {
		return nil, nil, err
	}
	sim, err := simulation.New(cfg, ev, c)
	if err != nil {
		return nil, nil, err
	}
	col := New(c)
	res, err := sim.Run()
	if err != nil {
		return nil, nil, err
	}
	return col.Result(), &res, nil
}
