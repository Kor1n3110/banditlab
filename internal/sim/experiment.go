// Package sim implements version v1 of the two-promotion experiment.
package sim

import (
	"errors"
	"math"
)

const Version = "v1"
const Runs = 100
const Alternating = "alternating"
const EpsilonGreedy = "epsilon_greedy"

type Params struct {
	Scenario string  `json:"scenario"`
	Steps    int     `json:"steps"`
	Epsilon  float64 `json:"epsilon"`
	Seed     int     `json:"seed"`
}

func (p Params) Validate() error {
	switch {
	case p.Scenario != "stable" && p.Scenario != "shift":
		return errors.New("scenario должен быть stable или shift")
	case p.Steps < 2 || p.Steps > 2000:
		return errors.New("steps должен быть от 2 до 2000")
	case math.IsNaN(p.Epsilon) || p.Epsilon < 0 || p.Epsilon > 1:
		return errors.New("epsilon должен быть от 0 до 1")
	case p.Seed < 0 || p.Seed > 2147483647:
		return errors.New("seed должен быть от 0 до 2147483647")
	}
	return nil
}

func AlternatingProfit(a, b []int) (int, error) {
	if len(a) != len(b) {
		return 0, errors.New("массивы исходов должны быть одной длины")
	}
	total := 0
	for i := range a {
		if alternating(i+1) == promoA {
			total += a[i]
		} else {
			total += b[i]
		}
	}
	return total, nil
}

type Result struct {
	Runs       int                `json:"runs"`
	ChangeStep *int               `json:"change_step"`
	Strategies map[string]Metrics `json:"strategies"`
}

func Experiment(p Params) (Result, error) {
	if err := p.Validate(); err != nil {
		return Result{}, err
	}
	return experiment(p, [2]string{Alternating, EpsilonGreedy}), nil
}

func experiment(p Params, order [2]string) Result {
	result := Result{Runs: Runs, ChangeStep: changeStep(p), Strategies: make(map[string]Metrics, 2)}
	series := [2]accumulator{newAccumulator(p.Steps), newAccumulator(p.Steps)}
	for run := 0; run < Runs; run++ {
		market := make([]outcome, p.Steps)
		fillMarket(market, result.ChangeStep, stream(p.Seed, run, environmentStream))
		for i, name := range order {
			curve := make([]int, p.Steps)
			simulate(curve, market, name, p.Epsilon, stream(p.Seed, run, decisionStream))
			series[i].add(curve)
		}
	}
	for i, name := range order {
		result.Strategies[name] = series[i].metrics()
	}
	return result
}

// The decision only observes earlier rewards. The market is indexed after the choice.
func simulate(curve []int, market []outcome, name string, epsilon float64, rng random) {
	var h history
	total := 0
	for i, pair := range market {
		arm := alternating(i + 1)
		if name == EpsilonGreedy {
			arm = h.greedy(i+1, epsilon, rng)
		}
		profit := pair[arm]
		total += profit
		h.observe(arm, profit)
		curve[i] = total
	}
}
