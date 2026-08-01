package cache

import lru "github.com/hashicorp/golang-lru/v2"

type Memory[K comparable, V any] struct {
	entries *lru.Cache[K, V]
}

func NewMemory[K comparable, V any](size int) (*Memory[K, V], error) {
	entries, err := lru.New[K, V](size)
	if err != nil {
		return nil, err
	}
	return &Memory[K, V]{entries: entries}, nil
}

func (m *Memory[K, V]) Get(key K) (V, bool) { return m.entries.Get(key) }

func (m *Memory[K, V]) Put(key K, value V) { m.entries.Add(key, value) }
