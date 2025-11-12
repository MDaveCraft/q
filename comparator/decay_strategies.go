package comparator

import (
	"math"
	"time"
)

type TimeAware interface {
	CreatedAtTime() time.Time
	BasePriority() int
}

func ZeroStrategy[T TimeAware]() ComparatorFunc[T] {
	return func(a, b T) int {
		if a.CreatedAtTime().Before(b.CreatedAtTime()) {
			return -1
		}
		if a.CreatedAtTime().After(b.CreatedAtTime()) {
			return 1
		}
		return 0
	}
}

// Higher priority wins Normal b.Priority - a.Priority
func NormalStrategy[T TimeAware]() ComparatorFunc[T] {
	return func(a, b T) int {
		return b.BasePriority() - a.BasePriority()
	}
}

// Linear decay = priority increases by 1 every X seconds
func LinearDecay[T TimeAware](interval time.Duration) ComparatorFunc[T] {
	return func(a, b T) int {
		now := time.Now()
		aAge := now.Sub(a.CreatedAtTime()) / interval
		bAge := now.Sub(b.CreatedAtTime()) / interval

		aEffective := a.BasePriority() + int(aAge)
		bEffective := b.BasePriority() + int(bAge)

		return bEffective - aEffective // Higher wins
	}
}

func ExponentialDecay[T TimeAware](halfLife time.Duration) ComparatorFunc[T] {
	return func(a, b T) int {
		now := time.Now()

		ageA := now.Sub(a.CreatedAtTime()).Seconds()
		ageB := now.Sub(b.CreatedAtTime()).Seconds()

		decayFactor := math.Ln2 / halfLife.Seconds() // λ = ln(2) / half-life

		aScore := float64(a.BasePriority()) * math.Exp(decayFactor*ageA)
		bScore := float64(b.BasePriority()) * math.Exp(decayFactor*ageB)

		// Inverse because higher score = higher priority
		if bScore > aScore {
			return 1
		} else if bScore < aScore {
			return -1
		}
		return 0
	}
}

func StepDecay[T TimeAware](stepInterval time.Duration, stepValue int) ComparatorFunc[T] {
	return func(a, b T) int {
		now := time.Now()

		aSteps := int(now.Sub(a.CreatedAtTime()) / stepInterval)
		bSteps := int(now.Sub(b.CreatedAtTime()) / stepInterval)

		aScore := a.BasePriority() + (aSteps * stepValue)
		bScore := b.BasePriority() + (bSteps * stepValue)

		return bScore - aScore
	}
}

// Note: Best for natural-feeling priority progression (e.g., jobs warm up slowly, peak, then stabilize)
func SigmoidDecay[T TimeAware](scale time.Duration) ComparatorFunc[T] {
	return func(a, b T) int {
		now := time.Now()

		aAge := now.Sub(a.CreatedAtTime()).Seconds()
		bAge := now.Sub(b.CreatedAtTime()).Seconds()

		scaleSec := scale.Seconds()

		sigmoid := func(x float64) float64 {
			return 1.0 / (1.0 + math.Exp(-x/scaleSec))
		}

		aScore := float64(a.BasePriority()) * sigmoid(aAge)
		bScore := float64(b.BasePriority()) * sigmoid(bAge)

		if bScore > aScore {
			return 1
		} else if bScore < aScore {
			return -1
		}
		return 0
	}
}