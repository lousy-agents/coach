package reviewanalysis

import "math"

// Interval is an estimate with the range that a two-sided interval gives it.
type Interval struct {
	Estimate float64 `json:"estimate"`
	Low      float64 `json:"low"`
	High     float64 `json:"high"`
}

// MeanInterval is Student's paired interval for the mean of one difference per task.
//
// leastStep is the smallest change one task can make. It bounds the spread from below: a few tasks that all gave the
// same difference would otherwise give an interval of no width, and with it certainty.
func MeanInterval(differences []float64, level, leastStep float64) Interval {
	n := float64(len(differences))
	mean := sum(differences) / n
	squares := 0.0
	for _, difference := range differences {
		squares += (difference - mean) * (difference - mean)
	}
	standardError := max(math.Sqrt(squares/(n-1)/n), leastStep/n)
	half := CriticalT(level, n-1) * standardError
	return Interval{Estimate: mean, Low: mean - half, High: mean + half}
}

// RatioInterval is the interval for the ratio of two means over the same tasks, worked out on the log scale from the
// linearised differences (delta method). It is false when a ratio or its spread cannot be computed.
func RatioInterval(treatment, comparator []float64, level float64) (Interval, bool) {
	n := float64(len(treatment))
	top, bottom := sum(treatment)/n, sum(comparator)/n
	if n < 2 || top <= 0 || bottom <= 0 {
		return Interval{}, false
	}
	differences := make([]float64, len(treatment))
	for i := range treatment {
		differences[i] = treatment[i]/top - comparator[i]/bottom
	}
	spread := MeanInterval(differences, level, 0)
	ratio := top / bottom
	interval := Interval{Estimate: ratio, Low: ratio * math.Exp(spread.Low), High: ratio * math.Exp(spread.High)}
	if math.IsInf(interval.High, 0) {
		return Interval{}, false
	}
	return interval, true
}

// CriticalT is the value that a t-distributed variable exceeds in size with probability 1 - level.
func CriticalT(level, degrees float64) float64 {
	low, high := 0.0, 1.0
	for tailProbability(high, degrees) > 1-level {
		high *= 2
	}
	for range 200 {
		middle := (low + high) / 2
		if tailProbability(middle, degrees) > 1-level {
			low = middle
		} else {
			high = middle
		}
	}
	return (low + high) / 2
}

// tailProbability is P(|T| > t) for whole degrees of freedom, by the finite series in Abramowitz and Stegun 26.7.3
// and 26.7.4.
func tailProbability(t, degrees float64) float64 {
	angle := math.Atan(t / math.Sqrt(degrees))
	sine, cosine := math.Sincos(angle)
	odd := math.Mod(degrees, 2) == 1
	term, first := 1.0, 2.0
	if odd {
		term, first = cosine, 3
	}
	series := 0.0
	for k := first; k <= degrees; k += 2 {
		series += term
		term *= cosine * cosine * (k - 1) / k
	}
	if odd {
		return 1 - 2/math.Pi*(angle+sine*series)
	}
	return 1 - sine*series
}

func sum(values []float64) float64 {
	total := 0.0
	for _, value := range values {
		total += value
	}
	return total
}
