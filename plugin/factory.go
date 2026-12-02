package plugin

import (
	"fmt"
	"sync"
)

type Factory func(part int, input string) (output string, err error)

type registry struct {
	factories map[int]Factory
	mu        sync.RWMutex
}

var (
	globalRegistry *registry
	once           sync.Once
)

func Register(id int, run Factory) error {
	r := getRegistry()
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.factories[id]; exists {
		return fmt.Errorf("id %d already registered", id)
	}
	r.factories[id] = run

	return nil
}

func GetFactory(id int) (Factory, bool) {
	r := getRegistry()
	r.mu.RLock()
	defer r.mu.RUnlock()

	run, exists := r.factories[id]
	return run, exists
}

func getRegistry() *registry {
	once.Do(func() {
		globalRegistry = &registry{
			factories: make(map[int]Factory),
		}
	})
	return globalRegistry
}