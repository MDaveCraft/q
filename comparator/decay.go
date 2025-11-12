package comparator

import (
	"time"
)

type StrategyName string

const (
	StrategyLinear      StrategyName = "linear"
	StrategyExponential StrategyName = "exponential"
	StrategyStep        StrategyName = "step"
	StrategySigmoid     StrategyName = "sigmoid"
	StrategyZero				StrategyName = "zero"
	StrategyNormal			StrategyName = "normal"
)

func GetStrategy[T TimeAware](name StrategyName) ComparatorFunc[T] {
	switch name {
	case StrategyZero:
		return ZeroStrategy[T]()
	case StrategyNormal:
		return NormalStrategy[T]()
	case StrategyLinear:
		return LinearDecay[T](30 * time.Second)
	case StrategyExponential:
		return ExponentialDecay[T](1 * time.Minute)
	case StrategyStep:
		return StepDecay[T](1*time.Minute, 10)
	case StrategySigmoid:
		return SigmoidDecay[T](2 * time.Minute)
	default:
		return ZeroStrategy[T]() // default fallback ....
	}
}