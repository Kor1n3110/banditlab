package sim

import "sort"

type Metrics struct {
	MeanCurve  []float64 `json:"mean_curve"`
	MeanFinal  float64   `json:"mean_final"`
	Worst5Mean float64   `json:"worst5_mean"`
}

type accumulator struct {
	sums   []int
	finals []int
}

func newAccumulator(steps int) accumulator {
	return accumulator{make([]int, steps), make([]int, 0, Runs)}
}

func (a *accumulator) add(curve []int) {
	for i, v := range curve {
		a.sums[i] += v
	}
	a.finals = append(a.finals, curve[len(curve)-1])
}

func (a *accumulator) metrics() Metrics {
	means := make([]float64, len(a.sums))
	for i, v := range a.sums {
		means[i] = float64(v) / float64(len(a.finals))
	}
	sort.Ints(a.finals)
	sum := 0
	for _, v := range a.finals[:5] {
		sum += v
	}
	return Metrics{means, means[len(means)-1], float64(sum) / 5}
}
