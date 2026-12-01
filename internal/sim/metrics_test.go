package sim

import "testing"

func TestWorstFiveKeepsTiesAndSign(t *testing.T) {
	a := newAccumulator(2)
	for i := 0; i < Runs; i++ {
		v := 10
		if i%20 == 0 {
			v = -10
		}
		a.add([]int{5, v})
	}
	m := a.metrics()
	if m.MeanCurve[0] != 5 || m.MeanCurve[1] != 9 || m.MeanFinal != 9 || m.Worst5Mean != -10 {
		t.Fatal(m)
	}
}
