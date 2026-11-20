package optimization

import (
	"errors"

	"github.com/genshinsim/gcsim/pkg/gcs/ast"
	"github.com/genshinsim/gcsim/pkg/gcs/parser"
	"github.com/genshinsim/gcsim/pkg/simulator"
)

// OptimizeConfig runs the KQM-standard substat optimizer on a config string and
// returns the config with the optimized substat lines inserted (same output as the
// CLI's -substatOptim mode). Used by the wasm build so a browser can optimize
// substats without the CLI.
func OptimizeConfig(cfg string, simopt simulator.Options, additionalOptions string, verbose bool) (string, error) {
	simopt.GZIPResult = false

	optionsMap := map[string]float64{
		"total_liquid_substats": 20,
		"indiv_liquid_cap":      10,
		"fixed_substats_count":  2,
		"verbose":               0,
		"fine_tune":             1,
		"show_substat_scalars":  1,
	}
	if verbose {
		optionsMap["verbose"] = 1
	}
	if additionalOptions != "" {
		parsed, err := parseOptimizerCfg(additionalOptions, optionsMap)
		if err != nil {
			return "", err
		}
		optionsMap = parsed
	}
	sugarLog := newLogger(optionsMap["verbose"] == 1)

	clean, err := removeSubstatLines(cfg)
	if errors.Is(err, errInvalidStats) {
		return "", err
	}

	file := ast.NewFile()
	p := parser.New(file, clean)
	simcfg, gcsl, err := p.Parse()
	if err != nil {
		return "", err
	}

	optimizer := NewSubstatOptimizer(optionsMap, sugarLog, optionsMap["verbose"] == 1)
	optimizer.Run(file, cfg, simopt, simcfg, gcsl)
	return optimizer.PrettyPrint(clean, optimizer.details), nil
}
