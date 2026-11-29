package proxy

import (
	"context"
	"net/url"
	"os"
	"strings"
)

// ResolveProxy returns the active proxy mode, detected scheme ("http" or "socks5"),
// and full proxy URL for manual mode. For system/direct modes, scheme and proxyURL are empty.
func (r *Runtime) ResolveProxy(ctx context.Context) (mode, scheme, proxyURL string, err error) {
	settings, err := r.service.currentSettings(ctx)
	if err != nil {
		return "", "", "", err
	}
	if settings.Mode != ModeManual {
		return string(settings.Mode), "", "", nil
	}
	scheme, err = r.service.cachedProxyProtocol(ctx, settings.Manual.Address)
	if err != nil {
		return "", "", "", err
	}
	address := (&url.URL{Scheme: scheme, Host: settings.Manual.Address}).String()
	return string(settings.Mode), scheme, address, nil
}

// CommandEnvironment applies the saved proxy mode to an installer subprocess.
func (r *Runtime) CommandEnvironment(ctx context.Context) ([]string, error) {
	mode, _, address, err := r.ResolveProxy(ctx)
	if err != nil {
		return nil, err
	}
	env := os.Environ()
	if mode == string(ModeSystem) {
		return env, nil
	}
	filtered := stripProxyEnv(env)
	if mode == string(ModeDirect) {
		return filtered, nil
	}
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
