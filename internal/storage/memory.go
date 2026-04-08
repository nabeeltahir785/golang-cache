package storage

import (
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const maxDatabases = 16

type MemoryStore struct {
	databases [maxDatabases]map[string]*Entry
	locks     [maxDatabases]sync.RWMutex
	currentDB int
	currentMu sync.RWMutex
}

func NewMemoryStore() *MemoryStore {
	store := &MemoryStore{}
	for i := range store.databases {
		store.databases[i] = make(map[string]*Entry)
	}
	return store
}

func (m *MemoryStore) Get(key string) *Entry {
	m.currentMu.RLock()
	dbIndex := m.currentDB
	m.currentMu.RUnlock()

	m.locks[dbIndex].RLock()
	entry, exists := m.databases[dbIndex][key]
	m.locks[dbIndex].RUnlock()

	if !exists {
		return nil
	}

	if entry.IsExpired() {
		m.locks[dbIndex].Lock()
		if e, ok := m.databases[dbIndex][key]; ok && e.IsExpired() {
			delete(m.databases[dbIndex], key)
		}
		m.locks[dbIndex].Unlock()
		return nil
	}

	return entry
}

func (m *MemoryStore) Set(key string, entry *Entry) {
	m.currentMu.RLock()
	dbIndex := m.currentDB
	m.currentMu.RUnlock()

	m.locks[dbIndex].Lock()
	m.databases[dbIndex][key] = entry
	m.locks[dbIndex].Unlock()
}

func (m *MemoryStore) Delete(keys ...string) int64 {
	m.currentMu.RLock()
	dbIndex := m.currentDB
	m.currentMu.RUnlock()

	m.locks[dbIndex].Lock()
	defer m.locks[dbIndex].Unlock()

	var deletedCount int64
	for _, key := range keys {
		if _, exists := m.databases[dbIndex][key]; exists {
			delete(m.databases[dbIndex], key)
			deletedCount++
		}
	}
	return deletedCount
}

func (m *MemoryStore) Exists(key string) bool {
	return m.Get(key) != nil
}

func (m *MemoryStore) Keys(pattern string) []string {
	m.currentMu.RLock()
	dbIndex := m.currentDB
	m.currentMu.RUnlock()

	m.locks[dbIndex].RLock()
	defer m.locks[dbIndex].RUnlock()

	matchingKeys := make([]string, 0)
	for key, entry := range m.databases[dbIndex] {
		if entry.IsExpired() {
			continue
		}
		if matchesPattern(pattern, key) {
			matchingKeys = append(matchingKeys, key)
		}
	}
	return matchingKeys
}

func (m *MemoryStore) Rename(oldKey, newKey string) bool {
	m.currentMu.RLock()
	dbIndex := m.currentDB
	m.currentMu.RUnlock()

	m.locks[dbIndex].Lock()
	defer m.locks[dbIndex].Unlock()

	entry, exists := m.databases[dbIndex][oldKey]
	if !exists || entry.IsExpired() {
		return false
	}

	delete(m.databases[dbIndex], oldKey)
	m.databases[dbIndex][newKey] = entry
	return true
}

func (m *MemoryStore) Type(key string) string {
	entry := m.Get(key)
	if entry == nil {
		return "none"
	}
	return entry.DataType.String()
}

func (m *MemoryStore) SetExpiry(key string, expiresAt time.Time) bool {
	m.currentMu.RLock()
	dbIndex := m.currentDB
	m.currentMu.RUnlock()

	m.locks[dbIndex].Lock()
	defer m.locks[dbIndex].Unlock()

	entry, exists := m.databases[dbIndex][key]
	if !exists || entry.IsExpired() {
		return false
	}

	entry.SetExpiry(expiresAt)
	return true
}

func (m *MemoryStore) GetTTL(key string) int64 {
	entry := m.Get(key)
	if entry == nil {
		return -2
	}

	ttl := entry.TTL()
	switch ttl {
	case -1:
		return -1
	case -2:
		return -2
	default:
		return int64(ttl.Seconds())
	}
}

func (m *MemoryStore) GetPTTL(key string) int64 {
	entry := m.Get(key)
	if entry == nil {
		return -2
	}

	ttl := entry.TTL()
	switch ttl {
	case -1:
		return -1
	case -2:
		return -2
	default:
		return ttl.Milliseconds()
	}
}

func (m *MemoryStore) SelectDB(index int) bool {
	if index < 0 || index >= maxDatabases {
		return false
	}

	m.currentMu.Lock()
	m.currentDB = index
	m.currentMu.Unlock()
	return true
}

func (m *MemoryStore) CurrentDB() int {
	m.currentMu.RLock()
	defer m.currentMu.RUnlock()
	return m.currentDB
}

func (m *MemoryStore) DBSize() int64 {
	m.currentMu.RLock()
	dbIndex := m.currentDB
	m.currentMu.RUnlock()

	m.locks[dbIndex].RLock()
	defer m.locks[dbIndex].RUnlock()

	var count int64
	for _, entry := range m.databases[dbIndex] {
		if !entry.IsExpired() {
			count++
		}
	}
	return count
}

func (m *MemoryStore) FlushDB() {
	m.currentMu.RLock()
	dbIndex := m.currentDB
	m.currentMu.RUnlock()

	m.locks[dbIndex].Lock()
	m.databases[dbIndex] = make(map[string]*Entry)
	m.locks[dbIndex].Unlock()
}

func (m *MemoryStore) GetAllEntries() map[string]*Entry {
	m.currentMu.RLock()
	dbIndex := m.currentDB
	m.currentMu.RUnlock()

	m.locks[dbIndex].RLock()
	defer m.locks[dbIndex].RUnlock()

	snapshot := make(map[string]*Entry, len(m.databases[dbIndex]))
	for key, entry := range m.databases[dbIndex] {
		if !entry.IsExpired() {
			snapshot[key] = entry
		}
	}
	return snapshot
}

func (m *MemoryStore) KeyCount() int64 {
	var total int64
	for i := 0; i < maxDatabases; i++ {
		m.locks[i].RLock()
		for _, entry := range m.databases[i] {
			if !entry.IsExpired() {
				total++
			}
		}
		m.locks[i].RUnlock()
	}
	return total
}

func matchesPattern(pattern, key string) bool {
	if pattern == "*" {
		return true
	}

	matched, err := filepath.Match(pattern, key)
	if err != nil {
		return strings.HasPrefix(key, strings.TrimRight(pattern, "*?"))
	}
	return matched
}
