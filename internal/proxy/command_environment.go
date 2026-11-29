package proxy

import (
	"context"
	"net/url"
	"os"
	"strings"
)

// CommandEnvironment applies the saved proxy mode to an installer subprocess.
func (r *Runtime) CommandEnvironment(ctx context.Context) ([]string, error) {
	settings, err := r.service.currentSettings(ctx)
	if err != nil {
		return nil, err
	}
	env := os.Environ()
	if settings.Mode == ModeSystem {
		return env, nil
	}
	filtered := stripProxyEnv(env)
	if settings.Mode == ModeDirect {
		return filtered, nil
	}
	scheme, err := r.service.cachedProxyProtocol(ctx, settings.Manual.Address)
	if err != nil {
		return nil, err
	}
	address := (&url.URL{Scheme: scheme, Host: settings.Manual.Address}).String()
	return append(filtered, "http_proxy="+address, "https_proxy="+address, "all_proxy="+address,
		"no_proxy=localhost,.localhost,127.0.0.0/8,::1"), nil
}

func stripProxyEnv(environ []string) []string {
	filtered := make([]string, 0, len(environ))
	for _, entry := range environ {
		name, _, _ := strings.Cut(entry, "=")
		switch strings.ToLower(name) {
		case "http_proxy", "https_proxy", "all_proxy", "ftp_proxy", "no_proxy":
			continue
		}
		filtered = append(filtered, entry)
	}
	return filtered
}
