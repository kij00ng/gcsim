package main

// 원신 DPS 사이트용 추가 함수 (gcsim 본체는 그대로 두고 이 파일만 추가)
//   simulateSeed(seed)        : simulate()와 같지만 시드를 지정한다 → 후보끼리 같은 난수로 비교
//   fitRun(cfg, "seed,seed,…") : 주옵션·부옵션 맞춤용 짧은 계산 (pkg/fitstats). JSON 문자열
//   fitEach(cfg, "seed,seed,…"): 같은 계산을 시드마다 따로 (fitRun 결과의 배열). 사이트가 여러 워커에 나눠 돌린 뒤 시드 순서대로 합친다
//   optimizeSubstats(cfg, opt): KQM 표준 부옵션 최적화 (CLI의 -substatOptim과 같은 결과), Promise<string>

import (
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"syscall/js"

	"github.com/genshinsim/gcsim/pkg/agg"
	"github.com/genshinsim/gcsim/pkg/fitstats"
	"github.com/genshinsim/gcsim/pkg/gcs/ast"
	"github.com/genshinsim/gcsim/pkg/gcs/eval"
	"github.com/genshinsim/gcsim/pkg/optimization"
	"github.com/genshinsim/gcsim/pkg/simulation"
	"github.com/genshinsim/gcsim/pkg/simulator"
)

func init() {
	js.Global().Set("simulateSeed", js.FuncOf(simulateSeed))
	js.Global().Set("fitRun", js.FuncOf(fitRun))
	js.Global().Set("fitEach", js.FuncOf(fitEach))
	js.Global().Set("optimizeSubstats", js.FuncOf(optimizeSubstats))
}

func simulateSeed(this js.Value, args []js.Value) (out interface{}) {
	defer func() {
		if r := recover(); r != nil {
			out = errorRecover(r)
		}
	}()

	seed, err := strconv.ParseInt(args[0].String(), 10, 64)
	if err != nil {
		return marshal(err)
	}

	cpycfg := simcfg.Copy()
	program := gcsl.Copy()
	core, err := simulation.NewCore(seed, false, cpycfg)
	if err != nil {
		return marshal(err)
	}
	file := ast.NewFile()
	ev, err := eval.NewEvaluator(file, program, core)
	if err != nil {
		return marshal(err)
	}
	sim, err := simulation.New(cpycfg, ev, core)
	if err != nil {
		return marshal(err)
	}
	result, err := sim.Run()
	if err != nil {
		return marshal(err)
	}

	summary := agg.Summarize(&result)
	buffer, err = summary.MarshalMsg(buffer[:0])
	if err != nil {
		return marshal(err)
	}
	dst := js.Global().Get("Uint8Array").New(len(buffer))
	if js.CopyBytesToJS(dst, buffer) != len(buffer) {
		return marshal(errors.New("BytesToJS: copied array was the incorrect size"))
	}
	return dst
}

func fitRun(this js.Value, args []js.Value) interface{} {
	return fitWith(args, func(p *fitstats.Program, seeds []int64) (any, error) { return p.RunMerged(seeds) })
}

func fitEach(this js.Value, args []js.Value) interface{} {
	return fitWith(args, func(p *fitstats.Program, seeds []int64) (any, error) {
		out := make([]*fitstats.Merged, len(seeds))
		for i := range seeds {
			var err error
			if out[i], err = p.RunMerged(seeds[i : i+1]); err != nil {
				return nil, err
			}
		}
		return out, nil
	})
}

func fitWith(args []js.Value, run func(p *fitstats.Program, seeds []int64) (any, error)) (out interface{}) {
	defer func() {
		if r := recover(); r != nil {
			out = errorRecover(r)
		}
	}()

	p, err := fitstats.Parse(args[0].String())
	if err != nil {
		return marshal(err)
	}
	var seeds []int64
	for _, f := range strings.Split(args[1].String(), ",") {
		seed, err := strconv.ParseInt(f, 10, 64)
		if err != nil {
			return marshal(err)
		}
		seeds = append(seeds, seed)
	}
	res, err := run(p, seeds)
	if err != nil {
		return marshal(err)
	}
	b, err := json.Marshal(res)
	if err != nil {
		return marshal(err)
	}
	return string(b)
}

func optimizeSubstats(this js.Value, args []js.Value) interface{} {
	in := args[0].String()
	extra := ""
	if len(args) > 1 && args[1].Type() == js.TypeString {
		extra = args[1].String()
	}
	handler := js.FuncOf(func(_ js.Value, p []js.Value) interface{} {
		resolve := p[0]
		go func() {
			defer func() {
				if r := recover(); r != nil {
					resolve.Invoke(errorRecover(r))
				}
			}()
			res, err := optimization.OptimizeConfig(in, simulator.Options{}, extra, false)
			if err != nil {
				resolve.Invoke(marshal(err))
				return
			}
			resolve.Invoke(res)
		}()
		return nil
	})
	return js.Global().Get("Promise").New(handler)
}
