package basenova

import (
	"sync"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

var menuIconCache sync.Map

// Lucide parses a 24x24 Lucide SVG body using stroke-width 2 and currentColor.
func Lucide(body string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">` + body + `</svg>`))
}

// MenuIcon converts and caches a Lucide SVG as a template ui.MenuIcon for popover menus.
func MenuIcon(svg *ui.SVG) ui.MenuIcon {
	if svg == nil {
		return nil
	}
	if cached, ok := menuIconCache.Load(svg); ok {
		return cached.(ui.MenuIcon)
	}
	icon, err := mygo.NewMenuIconSVG(svg, true)
	if err != nil || icon == nil {
		return nil
	}
	actual, _ := menuIconCache.LoadOrStore(svg, ui.MenuIcon(icon))
	return actual.(ui.MenuIcon)
}

// Shared Lucide icons used by basenova controls and overlays.
var (
	IconCopy           = Lucide(`<rect width="14" height="14" x="8" y="8" rx="2" ry="2"/><path d="M4 16c-1.1 0-2-.9-2-2V4c0-1.1.9-2 2-2h10c1.1 0 2 .9 2 2"/>`)
	IconCheckCircle    = Lucide(`<circle cx="12" cy="12" r="10"/><path d="m9 12 2 2 4-4"/>`)
	IconAlertCircle    = Lucide(`<circle cx="12" cy="12" r="10"/><line x1="12" x2="12" y1="8" y2="12"/><line x1="12" x2="12.01" y1="16" y2="16"/>`)
	IconX              = Lucide(`<path d="M18 6 6 18"/><path d="m6 6 12 12"/>`)
	IconChevronsUpDown = Lucide(`<path d="m7 15 5 5 5-5"/><path d="m7 9 5-5 5 5"/>`)
	IconRefresh        = Lucide(`<path d="M20 7v5h-5M4 17v-5h5"/><path d="M6 7a7 7 0 0 1 12-1l2 6M4 12l2 6a7 7 0 0 0 12-1"/>`)
)
