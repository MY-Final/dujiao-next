package newapiauth

import (
	"sync"

	"github.com/dujiao-next/internal/config"
)

type ConfigStore struct {
	mu  sync.RWMutex
	cfg config.NewAPIAuthConfig
}

func NewConfigStore(cfg config.NewAPIAuthConfig) *ConfigStore {
	return &ConfigStore{cfg: cfg}
}

func (s *ConfigStore) SetConfig(cfg config.NewAPIAuthConfig) {
	if s == nil {
		return
	}
	s.mu.Lock()
	s.cfg = cfg
	s.mu.Unlock()
}

func (s *ConfigStore) Config() config.NewAPIAuthConfig {
	if s == nil {
		return config.NewAPIAuthConfig{}
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.cfg
}
