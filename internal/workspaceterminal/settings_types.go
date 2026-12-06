package workspaceterminal

import "sync"

type Service struct {
	settingsMu sync.Mutex
}

// TerminalOption describes a supported host and its current availability.
type TerminalOption struct {
	ID        string `json:"id"`
	Label     string `json:"label"`
	Available bool   `json:"available"`
}

// TerminalSettings contains the saved host and the choices on this platform.
// Selected is empty when the saved preference needs to be replaced.
type TerminalSettings struct {
	Selected string           `json:"selected"`
	Options  []TerminalOption `json:"options"`
}
