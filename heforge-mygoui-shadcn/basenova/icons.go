package basenova

import "github.com/egoist/mygo/ui"

// Lucide parses a 24x24 Lucide SVG body using stroke-width 2 and currentColor.
func Lucide(body string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">` + body + `</svg>`))
}

// Shared Lucide icons exported for callers that reuse Base Nova semantic glyphs.
var (
	IconCopy           = Lucide(`<rect width="14" height="14" x="8" y="8" rx="2" ry="2"/><path d="M4 16c-1.1 0-2-.9-2-2V4c0-1.1.9-2 2-2h10c1.1 0 2 .9 2 2"/>`)
	IconCheckCircle    = Lucide(`<circle cx="12" cy="12" r="10"/><path d="m9 12 2 2 4-4"/>`)
	IconAlertCircle    = Lucide(`<circle cx="12" cy="12" r="10"/><line x1="12" x2="12" y1="8" y2="12"/><line x1="12" x2="12.01" y1="16" y2="16"/>`)
	IconAlertTriangle  = Lucide(`<path d="m21.73 18-8-14a2 2 0 0 0-3.48 0l-8 14A2 2 0 0 0 4 21h16a2 2 0 0 0 1.73-3"/><path d="M12 9v4"/><path d="M12 17h.01"/>`)
	IconChevronsUpDown = Lucide(`<path d="m7 15 5 5 5-5"/><path d="m7 9 5-5 5 5"/>`)
	IconChevronDown    = Lucide(`<path d="m6 9 6 6 6-6"/>`)
	IconChevronRight   = Lucide(`<path d="m9 18 6-6-6-6"/>`)
	IconRefresh        = Lucide(`<path d="M20 7v5h-5M4 17v-5h5"/><path d="M6 7a7 7 0 0 1 12-1l2 6M4 12l2 6a7 7 0 0 0 12-1"/>`)
	IconSearch         = Lucide(`<circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/>`)
	IconMinus          = Lucide(`<path d="M5 12h14"/>`)
	IconPlus           = Lucide(`<path d="M5 12h14"/><path d="M12 5v14"/>`)

	iconCheck = Lucide(`<path d="M20 6 9 17l-5-5"/>`)
	iconX     = Lucide(`<path d="M18 6 6 18"/><path d="m6 6 12 12"/>`)
)
