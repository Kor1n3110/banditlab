package sim

type arm uint8

const (
	promoA arm = iota
	promoB
)

type random interface{ Float64() float64 }

func alternating(step int) arm { return arm((step - 1) % 2) }

type history struct{ sum, count [2]int }

func (h *history) observe(a arm, profit int) {
	h.sum[a] += profit
	h.count[a]++
}

func (h *history) greedy(step int, epsilon float64, rng random) arm {
	if step <= 2 {
		return alternating(step)
	}
	if rng.Float64() < epsilon {
		if rng.Float64() < 0.5 {
			return promoA
		}
		return promoB
	}
	// Both arms were observed during warm-up. Cross multiplication preserves ties.
	if h.sum[promoB]*h.count[promoA] > h.sum[promoA]*h.count[promoB] {
		return promoB
	}
	return promoA
}
