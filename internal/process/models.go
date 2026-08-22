package process

type Process struct {
	PID       int32   `json:"pid"`
	Name      string  `json:"name"`
	Exe       string  `json:"exe"`
	CPU       float64 `json:"cpu"`
	Memory    uint64  `json:"memory"`
	Title     string  `json:"title"`
	Handle    uintptr `json:"-"`
	HasWindow bool    `json:"hasWindow"`
}
