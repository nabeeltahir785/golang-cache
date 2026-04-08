package storage

import (
	"log"
	"sync"
	"time"
)

type ExpirationManager struct {
	store       *MemoryStore
	interval    time.Duration
	stopChannel chan struct{}
	wg          sync.WaitGroup
}

func NewExpirationManager(store *MemoryStore, interval time.Duration) *ExpirationManager {
	return &ExpirationManager{
		store:       store,
		interval:    interval,
		stopChannel: make(chan struct{}),
	}
}

func (em *ExpirationManager) Start() {
	em.wg.Add(1)
	go em.sweepLoop()
	log.Println("[expiry] background expiration manager started")
}

func (em *ExpirationManager) Stop() {
	close(em.stopChannel)
	em.wg.Wait()
	log.Println("[expiry] background expiration manager stopped")
}

func (em *ExpirationManager) sweepLoop() {
	defer em.wg.Done()

	ticker := time.NewTicker(em.interval)
	defer ticker.Stop()

	for {
		select {
		case <-em.stopChannel:
			return
		case <-ticker.C:
			em.sweepAllDatabases()
		}
	}
}

func (em *ExpirationManager) sweepAllDatabases() {
	for dbIndex := 0; dbIndex < maxDatabases; dbIndex++ {
		em.sweepDatabase(dbIndex)
	}
}

func (em *ExpirationManager) sweepDatabase(dbIndex int) {
	em.store.locks[dbIndex].RLock()
	expiredKeys := make([]string, 0)
	for key, entry := range em.store.databases[dbIndex] {
		if entry.IsExpired() {
			expiredKeys = append(expiredKeys, key)
		}
	}
	em.store.locks[dbIndex].RUnlock()

	if len(expiredKeys) == 0 {
		return
	}

	em.store.locks[dbIndex].Lock()
	for _, key := range expiredKeys {
		if entry, exists := em.store.databases[dbIndex][key]; exists && entry.IsExpired() {
			delete(em.store.databases[dbIndex], key)
		}
	}
	em.store.locks[dbIndex].Unlock()
}
