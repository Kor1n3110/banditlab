package sim

import (
	"reflect"
	"testing"
)

type fixed float64

func (u fixed) Float64() float64 { return float64(u) }

type sequence struct {
	values []float64
	n      int
}

func (s *sequence) Float64() float64 { v := s.values[s.n]; s.n++; return v }

func TestAlternatingProfit(t *testing.T) {
	a := []int{10, 10, 10, 10, 10, 10, 10, 10, 10, 10}
	for _, tc := range []struct {
		a, b []int
		want int
		fail bool
	}{
		{a, make([]int, 10), 50, false}, {nil, nil, 0, false}, {a, nil, 0, true},
	} {
		got, err := AlternatingProfit(tc.a, tc.b)
		if got != tc.want || (err != nil) != tc.fail {
			t.Fatalf("got %d, %v", got, err)
		}
	}
}

func TestDeterministicChoices(t *testing.T) {
	market := make([]outcome, 10)
	for i := range market {
		market[i] = outcome{10, 0}
	}
	for name, want := range map[string][]int{
		Alternating:   {10, 10, 20, 20, 30, 30, 40, 40, 50, 50},
		EpsilonGreedy: {10, 10, 20, 30, 40, 50, 60, 70, 80, 90},
	} {
		got := make([]int, 10)
		simulate(got, market, name, 0, fixed(.5))
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("%s: %v", name, got)
		}
	}
}

func TestMarketBoundary(t *testing.T) {
	p := Params{Scenario: "shift", Steps: 5}
	market := make([]outcome, 5)
	change := changeStep(p)
	fillMarket(market, change, fixed(.90))
	if *change != 3 || !reflect.DeepEqual(market, []outcome{{5, 8}, {5, 8}, {5, -40}, {5, -40}, {5, -40}}) {
		t.Fatal(change, market)
	}
	fillMarket(market, nil, fixed(.95))
	if market[0][1] != -40 {
		t.Fatal("threshold must be strict")
	}
}

func TestExplorationAndTies(t *testing.T) {
	h := history{}
	rng := &sequence{values: []float64{.99, .75, .99, .25}}
	for i, want := range []arm{promoA, promoB, promoB, promoA} {
		got := h.greedy(i+1, 1, rng)
		if got != want {
			t.Fatal(i, got)
		}
		h.observe(got, 5)
	}
	if rng.n != 4 || h.greedy(5, 0, fixed(.2)) != promoA {
		t.Fatal(h, rng.n)
	}
}

func TestReproducibility(t *testing.T) {
	for _, p := range []Params{{"stable", 2, 1, 0}, {"shift", 2000, 0, 2147483647}, {"shift", 501, .1, 42}} {
		a, err := Experiment(p)
		if err != nil {
			t.Fatal(err)
		}
		b, _ := Experiment(p)
		c := experiment(p, [2]string{EpsilonGreedy, Alternating})
		if !reflect.DeepEqual(a, b) || !reflect.DeepEqual(a, c) {
			t.Fatal("output changed", p)
		}
		for _, m := range a.Strategies {
			if len(m.MeanCurve) != p.Steps || m.MeanFinal != m.MeanCurve[p.Steps-1] {
				t.Fatal("curve length or final", p)
			}
		}
	}
}

func TestParameterBounds(t *testing.T) {
	valid := Params{"stable", 2, 0, 0}
	for name, edit := range map[string]func(*Params){
		"too many steps":   func(p *Params) { p.Steps = 2001 },
		"negative epsilon": func(p *Params) { p.Epsilon = -.01 },
		"negative seed":    func(p *Params) { p.Seed = -1 },
	} {
		p := valid
		edit(&p)
		if _, err := Experiment(p); err == nil {
			t.Errorf("%s: accepted %+v", name, p)
		}
	}
}

func TestModelV1Reference(t *testing.T) {
	got, err := Experiment(Params{"shift", 5, 0.1, 42})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]Metrics{
		Alternating:   {MeanCurve: []float64{5, 11.56, 16.56, 14, 19}, MeanFinal: 19, Worst5Mean: -17},
		EpsilonGreedy: {MeanCurve: []float64{5, 11.56, 11.7, 10.01, 10.18}, MeanFinal: 10.18, Worst5Mean: -36.2},
	}
	if !reflect.DeepEqual(got.Strategies, want) {
		t.Fatalf("v1 reference changed: %+v", got)
	}
}
