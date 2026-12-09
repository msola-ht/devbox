//go:build windows || (darwin && !ios)

package workspaceterminal

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"

	"devbox/internal/configfile"
	"devbox/internal/devtools"
)

const (
	defaultTerminalID    = "system"
	terminalSettingsFile = "terminal.json"
)

var errInvalidPreference = errors.New("工作区终端设置无效，请在设置中重新选择终端")

// Each host owns its native discovery and launch. Session preparation is shared.
type terminalHost struct {
	id     string
	label  string
	locate func() (string, error)
	launch func(*os.Root, devtools.WorkspaceTerminalPaths, string, func() error) error
}

type terminalPreference struct {
	Terminal string `json:"terminal"`
}

func findHost(id string) (terminalHost, bool) {
	index := slices.IndexFunc(terminalHosts, func(host terminalHost) bool { return host.id == id })
	if index < 0 {
		return terminalHost{}, false
	}
	return terminalHosts[index], true
}

func (host terminalHost) resolve() (string, error) {
	target, err := host.locate()
	if err != nil {
		return "", fmt.Errorf("%s 当前不可用，请检查安装或在设置中重新选择终端：%w", host.label, err)
	}
	return target, nil
}

// GetSettings reads the preference and discovers available hosts without opening any.
func (s *Service) GetSettings(ctx context.Context) (TerminalSettings, error) {
	if err := ctx.Err(); err != nil {
		return TerminalSettings{}, err
	}
	selected, err := s.readHost()
	if err != nil && !errors.Is(err, errInvalidPreference) {
		return TerminalSettings{}, err
	}
	settings := TerminalSettings{Selected: selected.id, Options: make([]TerminalOption, 0, len(terminalHosts))}
	for _, host := range terminalHosts {
		if err := ctx.Err(); err != nil {
			return TerminalSettings{}, err
		}
		_, err := host.locate()
		settings.Options = append(settings.Options, TerminalOption{
			ID: host.id, Label: host.label, Available: err == nil,
		})
	}
	return settings, ctx.Err()
}

// SaveTerminal validates the choice and persists it before reporting success.
func (s *Service) SaveTerminal(id string) error {
	host, found := findHost(id)
	if !found {
		return errors.New("当前平台不支持所选终端")
	}
	s.settingsMu.Lock()
	defer s.settingsMu.Unlock()
	if _, err := host.resolve(); err != nil {
		return err
	}
	if err := configfile.Write(terminalSettingsFile, terminalPreference{Terminal: id}); err != nil {
		return fmt.Errorf("无法保存终端设置：%w", err)
	}
	return nil
}

func (s *Service) readHost() (terminalHost, error) {
	s.settingsMu.Lock()
	defer s.settingsMu.Unlock()
	data, found, err := configfile.Read(terminalSettingsFile)
	if err != nil {
		return terminalHost{}, fmt.Errorf("无法读取终端设置：%w", err)
	}
	var preference terminalPreference
	if !found {
		preference.Terminal = defaultTerminalID
	} else if err := json.Unmarshal(data, &preference); err != nil {
		return terminalHost{}, errInvalidPreference
	}
	host, found := findHost(preference.Terminal)
	if !found {
		return terminalHost{}, errInvalidPreference
	}
	return host, nil
}
