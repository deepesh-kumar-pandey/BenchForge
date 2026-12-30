package metrics

import "time"

type Report struct {
	Name     string
	Type     string
	Duration time.Duration
	Detail   Detail
}

type Outcome struct {
	Duration time.Duration
	Detail   Detail
}

type Detail interface {
	Kind() string
}
