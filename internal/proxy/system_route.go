package proxy

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"runtime"
	"sync"
	"time"

	"devbox/internal/localcmd"
	"devbox/internal/readcache"

	"github.com/egoist/mygo/netproxy"
)

const systemRouteCommand = "--devbox-system-proxy-route"

var systemRoutes struct {
	sync.Mutex
	byTarget map[string]*readcache.Cache[*url.URL]
}

// systemRoute isolates platform resolvers so request cancellation also stops
// a blocked PAC lookup. Successful routes, including direct, live for five seconds.
func systemRoute(req *http.Request, refresh bool) (*url.URL, error) {
	switch runtime.GOOS {
	case "darwin", "linux", "windows":
	default:
		return nil, nil // MyGo has no system resolver on these platforms.
	}

	ctx, cancel := context.WithTimeout(req.Context(), 6*time.Second)
	defer cancel()
	target := url.URL{Scheme: req.URL.Scheme, Host: req.URL.Host, Path: "/"}
	key := target.String()
	systemRoutes.Lock()
	cache := systemRoutes.byTarget[key]
	if cache == nil {
		if systemRoutes.byTarget == nil || len(systemRoutes.byTarget) >= 256 {
			systemRoutes.byTarget = make(map[string]*readcache.Cache[*url.URL])
		}
		cache = &readcache.Cache[*url.URL]{}
		systemRoutes.byTarget[key] = cache
	}
	systemRoutes.Unlock()
	address, err := cache.Read(ctx, refresh, 5*time.Second, func(ctx context.Context) (*url.URL, error) {
		return querySystemRoute(ctx, target)
	})
	if err != nil || address == nil {
		return nil, err
	}
	result := *address
	return &result, nil
}

func querySystemRoute(ctx context.Context, target url.URL) (*url.URL, error) {
	executable, err := os.Executable()
	if err != nil {
		return nil, err
	}
	env := stripProxyEnv(os.Environ())
	output, err := localcmd.Output(ctx, executable, []string{systemRouteCommand, target.String()}, env)
	if err != nil || len(output) == 0 {
		return nil, err
	}
	return url.Parse(string(output))
}

// HandleSystemRouteCommand handles the child entry before MyGo starts.
func HandleSystemRouteCommand(args []string) (bool, error) {
	if len(args) < 2 || args[1] != systemRouteCommand {
		return false, nil
	}
	if len(args) != 3 {
		return true, errors.New("system proxy target is required")
	}
	req, err := http.NewRequest(http.MethodGet, args[2], nil)
	if err != nil {
		return true, err
	}
	if req.URL.Host == "" || (req.URL.Scheme != "http" && req.URL.Scheme != "https") {
		return true, errors.New("invalid system proxy target")
	}
	address, err := netproxy.Proxy(req)
	if err != nil || address == nil {
		return true, err
	}
	_, err = fmt.Fprint(os.Stdout, address.String())
	return true, err
}
