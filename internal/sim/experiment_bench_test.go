package sim

import "testing"

var benchResult Result

func BenchmarkExperiment(b *testing.B) {
	p := Params{Scenario: "shift", Steps: 2000, Epsilon: .1, Seed: 42}
	b.ReportAllocs()
	for b.Loop() {
		r, err := Experiment(p)
		if err != nil {
			b.Fatal(err)
		}
		benchResult = r
	}
}
