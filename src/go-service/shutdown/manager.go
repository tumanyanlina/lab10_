package shutdown

import (
	"context"
	"log"
	"sync"
)

type shutdownHook struct {
	name string
	hook func(context.Context) error
}

type Manager struct {
	mu    sync.Mutex
	hooks []shutdownHook
}

func NewManager() *Manager {
	return &Manager{
		hooks: make([]shutdownHook, 0),
	}
}

func (m *Manager) Register(name string, hook func(context.Context) error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.hooks = append(m.hooks, shutdownHook{name: name, hook: hook})
	log.Printf("Registered shutdown hook: %s", name)
}

func (m *Manager) Shutdown(ctx context.Context) error {
	m.mu.Lock()
	hooks := make([]shutdownHook, len(m.hooks))
	copy(hooks, m.hooks)
	m.mu.Unlock()

	for _, h := range hooks {
		if err := ctx.Err(); err != nil {
			return err
		}
		log.Printf("running shutdown hook: %s", h.name)
		if err := h.hook(ctx); err != nil {
			log.Printf("shutdown hook %s failed: %v", h.name, err)
			if ctx.Err() != nil {
				return ctx.Err()
			}
			continue
		}
		log.Printf("shutdown hook %s completed", h.name)
	}
	return nil
}
