package metrics

import (
	"errors"
	"math"
	"time"
)

func percentile(latencies []time.Duration, p float64) (time.Duration, error) {
	if len(latencies) == 0 {
		return 0, errors.New("no latencies provided")
	}

	if p <= 0 || p > 100 {
		return 0, errors.New("percentile must be greater than 0 and at most 100")
	}

	index := int(math.Ceil((p/100)*float64(len(latencies)))) - 1

	if index < 0 || index >= len(latencies) {
		return 0, errors.New("calculated index is out of bounds")
	}

	return latencies[index], nil
}
