package desktop

import (
	"encoding/json"
	"log"
	"slices"

	"devbox/internal/configfile"

	"github.com/egoist/mygo"
)

const preferencesFile = "desktop.json"

type desktopPreferences struct {
	Page           string           `json:"page"`
	SidebarOpen    bool             `json:"sidebarOpen"`
	Theme          mygo.ThemeSource `json:"theme"`
	Project        string           `json:"project,omitempty"`
	RecentProjects []string         `json:"recentProjects,omitempty"`
	DefaultProject string           `json:"defaultProject,omitempty"`
}

// Preferences owns the desktop settings on the UI thread and writes snapshots in order.
type Preferences struct {
	desktopPreferences
	pending chan desktopPreferences
	done    chan struct{}
}

func LoadPreferences() *Preferences {
	state, err := readPreferences()
	if err != nil {
		log.Printf("读取桌面偏好失败：%v", err)
	}
	prefs := &Preferences{
		desktopPreferences: state,
		pending:            make(chan desktopPreferences, 1),
		done:               make(chan struct{}),
	}
	go func() {
		defer close(prefs.done)
		for next := range prefs.pending {
			if err := configfile.Write(preferencesFile, next); err != nil {
				log.Printf("保存桌面偏好失败：%v", err)
			}
		}
	}()
	return prefs
}

func readPreferences() (desktopPreferences, error) {
	defaults := desktopPreferences{Page: "overview", SidebarOpen: true, Theme: mygo.ThemeDark}
	data, found, err := configfile.Read(preferencesFile)
	if err != nil || !found {
		return defaults, err
	}
	prefs := defaults
	if err := json.Unmarshal(data, &prefs); err != nil {
		return defaults, err
	}
	if !slices.ContainsFunc(pages, func(page pageDefinition) bool { return page.id == prefs.Page }) {
		prefs.Page = defaults.Page
	}
	if prefs.Theme != mygo.ThemeDark && prefs.Theme != mygo.ThemeLight {
		prefs.Theme = defaults.Theme
	}
	prefs.RecentProjects = prefs.RecentProjects[:min(maxRecentProjects, len(prefs.RecentProjects))]
	return prefs, nil
}

func (p *Preferences) save() {
	next := p.desktopPreferences
	next.RecentProjects = slices.Clone(next.RecentProjects)
	// A pending snapshot is superseded by the complete current state.
	select {
	case <-p.pending:
	default:
	}
	p.pending <- next
}

// Close finishes the last queued write after the window has closed.
func (p *Preferences) Close() {
	close(p.pending)
	<-p.done
}
