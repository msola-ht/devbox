package proxy

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
)

// Mode identifies how Devbox routes outbound traffic.
type Mode string

const (
	ModeSystem Mode = "system"
	ModeManual Mode = "manual"
	ModeDirect Mode = "direct"
)

// ManualConfig identifies the server shared by HTTP and SOCKS5 proxies.
type ManualConfig struct {
	Address string `json:"address"`
}

// Settings contains the effective mode and the last manual proxy.
type Settings struct {
	Mode   Mode         `json:"mode"`
	Manual ManualConfig `json:"manual"`
}

// SystemProxyKind identifies an enabled OS proxy setting.
type SystemProxyKind string

const (
	proxyHTTP          SystemProxyKind = "http"
	proxyHTTPS         SystemProxyKind = "https"
	proxySOCKS         SystemProxyKind = "socks"
	proxyAutoConfig    SystemProxyKind = "auto_config"
	proxyAutoDiscovery SystemProxyKind = "auto_discovery"
)

type SystemEntry struct {
	Kind    SystemProxyKind `json:"kind"`
	Address string          `json:"address"`
}

type RouteStatus string

const (
	routeDirect RouteStatus = "direct"
	routeProxy  RouteStatus = "proxy"
	routeError  RouteStatus = "error"
)

// SystemRoute describes a resolved route without credentials.
type SystemRoute struct {
	Status   RouteStatus `json:"status"`
	Protocol string      `json:"protocol"`
	Address  string      `json:"address"`
}

// SystemProxyInfo describes system settings and the routes used for example.com.
type SystemProxyInfo struct {
	SettingsAvailable bool          `json:"settingsAvailable"`
	Settings          []SystemEntry `json:"settings"`
	HTTP              SystemRoute   `json:"http"`
	HTTPS             SystemRoute   `json:"https"`
}

var errInvalidMode = errors.New("请选择有效的代理模式。")

func defaultSettings() Settings {
	return Settings{
		Mode:   ModeSystem,
		Manual: ManualConfig{Address: "127.0.0.1:7890"},
	}
}

func validMode(mode Mode) bool {
	return mode == ModeSystem || mode == ModeManual || mode == ModeDirect
}

func validHost(host string) bool {
	if net.ParseIP(host) != nil {
		return true
	}
	if len(host) == 0 || len(host) > 253 {
		return false
	}
	for label := range strings.SplitSeq(strings.TrimSuffix(host, "."), ".") {
		if len(label) == 0 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for i := range len(label) {
			c := label[i]
			if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-') {
				return false
			}
		}
	}
	return true
}

func normalizeManual(manual ManualConfig) (ManualConfig, error) {
	address := strings.ReplaceAll(strings.TrimSpace(manual.Address), "：", ":")
	if !strings.Contains(address, "://") {
		address = "http://" + address
	}
	parsed, err := url.Parse(address)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "socks5") || !validHost(parsed.Hostname()) ||
		parsed.User != nil || (parsed.Path != "" && parsed.Path != "/") ||
		parsed.RawQuery != "" || parsed.Fragment != "" {
		return ManualConfig{}, fmt.Errorf("请输入有效的代理地址，例如 127.0.0.1:7890。")
	}
	port, err := strconv.Atoi(parsed.Port())
	if err != nil || port < 1 || port > 65535 {
		return ManualConfig{}, fmt.Errorf("代理地址需要包含 1 到 65535 之间的端口。")
	}
	manual.Address = net.JoinHostPort(parsed.Hostname(), strconv.Itoa(port))
	return manual, nil
}

// ValidateManualAddress validates a manual proxy address using the same normalization rules as persistence.
func ValidateManualAddress(raw string) error {
	_, err := normalizeManual(ManualConfig{Address: raw})
	return err
}
