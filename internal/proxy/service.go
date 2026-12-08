package proxy

import (
	"context"
	"errors"
	"sync"
	"time"

	"devbox/internal/readcache"
)

// Service owns the proxy configuration and exposes the settings operations.
type Service struct {
	mu            sync.Mutex
	settings      *Settings
	system        readcache.Cache[SystemProxyInfo]
	protocolCache protocolEntry
}

type protocolEntry struct {
	mu       sync.Mutex
	address  string
	protocol string
	expires  time.Time
}

// Runtime exposes non-bound proxy helpers for internal Go services.
type Runtime struct {
	service *Service
}

// NewRuntime returns an internal proxy helper backed by service.
func NewRuntime(service *Service) *Runtime {
	return &Runtime{service: service}
}

// Get returns the current settings, or null if the file needs to be reset.
func (s *Service) Get(ctx context.Context) (*Settings, error) {
	settings, err := s.currentSettings(ctx)
	if errors.Is(err, errInvalidSettings) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &settings, nil
}

func (s *Service) currentSettings(ctx context.Context) (Settings, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return Settings{}, err
	}
	return s.load()
}

// GetSystemInfo returns the system proxy settings and current routes.
func (s *Service) GetSystemInfo(ctx context.Context) (SystemProxyInfo, error) {
	return ReadSystemInfo(ctx, s, false)
}

// ReadSystemInfo lets the native settings page refresh both proxy caches.
func ReadSystemInfo(ctx context.Context, s *Service, refresh bool) (SystemProxyInfo, error) {
	return s.system.Read(ctx, refresh, 30*time.Second, func(ctx context.Context) (SystemProxyInfo, error) {
		return systemInfo(ctx, refresh)
	})
}

// Save validates and persists settings before making them effective.
func (s *Service) Save(input Settings) (Settings, error) {
	return s.save(input.Mode, &input.Manual)
}

// SetMode changes the mode while retaining the manual address saved on disk.
func SetMode(s *Service, mode Mode) (Settings, error) {
	return s.save(mode, nil)
}

func (s *Service) save(mode Mode, manual *ManualConfig) (Settings, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	next, err := s.load()
	if err != nil {
		return Settings{}, err
	}
	if !validMode(mode) {
		return Settings{}, errInvalidMode
	}
	next.Mode = mode
	if mode == ModeManual && manual != nil {
		next.Manual, err = normalizeManual(*manual)
		if err != nil {
			return Settings{}, err
		}
	}
	return s.persist(next)
}

// Reset replaces the saved settings with the defaults.
func (s *Service) Reset() (Settings, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.persist(defaultSettings())
}

// Check checks a draft without saving it.
func (*Service) Check(ctx context.Context, input Settings) error {
	return checkConnection(ctx, input)
}

func (s *Service) load() (Settings, error) {
	if s.settings != nil {
		return *s.settings, nil
	}
	settings, err := loadSettings()
	if err != nil {
		return Settings{}, err
	}
	s.settings = &settings
	return settings, nil
}

func (s *Service) persist(settings Settings) (Settings, error) {
	if err := saveSettings(settings); err != nil {
		return Settings{}, err
	}
	s.settings = &settings
	s.protocolCache.clear()
	return settings, nil
}
