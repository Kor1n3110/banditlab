package sim

import "math/rand/v2"

type outcome [2]int

const (
	environmentStream uint64 = iota
	decisionStream
)

func stream(seed, run int, purpose uint64) *rand.Rand {
	return rand.New(rand.NewPCG(uint64(seed), uint64(run)*2+purpose))
}

func changeStep(p Params) *int {
	if p.Scenario == "stable" {
		return nil
	}
	step := p.Steps/2 + 1
	return &step
}

func fillMarket(market []outcome, change *int, rng random) {
	for i := range market {
		probability := 0.95
		if change != nil && i+1 >= *change {
			probability = 0.8
		}
		b := -40
		if rng.Float64() < probability {
			b = 8
		}
		market[i] = outcome{5, b}
	}
}
