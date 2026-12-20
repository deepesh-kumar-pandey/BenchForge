package metrics

import "time"

type Measurement struct {
	Latency    time.Duration
	Successful bool
	Error      error
}
