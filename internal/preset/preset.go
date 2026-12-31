package preset

type Preset struct {
	ID          string
	Name        string
	Description string
	Type        string
	Requests    int
	Concurrency int
	Timeout     string
}
