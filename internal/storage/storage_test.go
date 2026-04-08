package storage

import (
	"testing"
	"time"
)

func TestEntryIsExpiredNoExpiry(t *testing.T) {
	entry := NewStringEntry("value")
	if entry.IsExpired() {
		t.Error("entry without expiry should not be expired")
	}
}

func TestEntryIsExpiredFuture(t *testing.T) {
	entry := NewStringEntry("value")
	entry.SetExpiry(time.Now().Add(1 * time.Hour))
	if entry.IsExpired() {
		t.Error("entry with future expiry should not be expired")
	}
}

func TestEntryIsExpiredPast(t *testing.T) {
	entry := NewStringEntry("value")
	entry.SetExpiry(time.Now().Add(-1 * time.Second))
	if !entry.IsExpired() {
		t.Error("entry with past expiry should be expired")
	}
}

func TestEntrySetExpiryZero(t *testing.T) {
	entry := NewStringEntry("value")
	entry.SetExpiry(time.Now().Add(1 * time.Hour))
	entry.SetExpiry(time.Time{})
	if entry.ExpiresAt != nil {
		t.Error("zero time should clear expiry")
	}
}

func TestEntryClearExpiry(t *testing.T) {
	entry := NewStringEntry("value")
	entry.SetExpiry(time.Now().Add(1 * time.Hour))
	entry.ClearExpiry()
	if entry.ExpiresAt != nil {
		t.Error("ClearExpiry should set ExpiresAt to nil")
	}
}

func TestEntryTTLNoExpiry(t *testing.T) {
	entry := NewStringEntry("value")
	if entry.TTL() != -1 {
		t.Errorf("expected TTL -1 for no expiry, got %v", entry.TTL())
	}
}

func TestEntryTTLExpired(t *testing.T) {
	entry := NewStringEntry("value")
	entry.SetExpiry(time.Now().Add(-1 * time.Second))
	if entry.TTL() != -2 {
		t.Errorf("expected TTL -2 for expired key, got %v", entry.TTL())
	}
}

func TestEntryTTLActive(t *testing.T) {
	entry := NewStringEntry("value")
	entry.SetExpiry(time.Now().Add(10 * time.Second))
	ttl := entry.TTL()
	if ttl <= 0 || ttl > 10*time.Second {
		t.Errorf("expected TTL between 0 and 10s, got %v", ttl)
	}
}

func TestEntryTypeAccessors(t *testing.T) {
	stringEntry := NewStringEntry("hello")
	if stringEntry.AsString() != "hello" {
		t.Error("AsString failed")
	}

	listEntry := NewListEntry()
	if len(listEntry.AsList()) != 0 {
		t.Error("AsList should return empty slice")
	}

	setEntry := NewSetEntry()
	if len(setEntry.AsSet()) != 0 {
		t.Error("AsSet should return empty map")
	}

	hashEntry := NewHashEntry()
	if len(hashEntry.AsHash()) != 0 {
		t.Error("AsHash should return empty map")
	}

	ssEntry := NewSortedSetEntry()
	if ssEntry.AsSortedSet().Len() != 0 {
		t.Error("AsSortedSet should return empty sorted set")
	}
}

func TestDataTypeString(t *testing.T) {
	tests := []struct {
		dt       DataType
		expected string
	}{
		{TypeString, "string"},
		{TypeList, "list"},
		{TypeSet, "set"},
		{TypeHash, "hash"},
		{TypeSortedSet, "zset"},
		{DataType(99), "none"},
	}

	for _, tt := range tests {
		if tt.dt.String() != tt.expected {
			t.Errorf("DataType(%d).String() = %s, want %s", tt.dt, tt.dt.String(), tt.expected)
		}
	}
}

func TestSortedSetAdd(t *testing.T) {
	ss := NewSortedSet()
	if !ss.Add("alice", 100) {
		t.Error("first add should return true")
	}
	if ss.Add("alice", 200) {
		t.Error("update should return false")
	}
	score, _ := ss.Score("alice")
	if score != 200 {
		t.Errorf("expected updated score 200, got %f", score)
	}
}

func TestSortedSetRemove(t *testing.T) {
	ss := NewSortedSet()
	ss.Add("alice", 100)
	if !ss.Remove("alice") {
		t.Error("remove existing member should return true")
	}
	if ss.Remove("alice") {
		t.Error("remove non-existing member should return false")
	}
}

func TestSortedSetScore(t *testing.T) {
	ss := NewSortedSet()
	ss.Add("alice", 42.5)
	score, exists := ss.Score("alice")
	if !exists || score != 42.5 {
		t.Errorf("expected score 42.5, got %f, exists=%v", score, exists)
	}

	_, exists = ss.Score("nonexistent")
	if exists {
		t.Error("non-existent member should not exist")
	}
}

func TestSortedSetLen(t *testing.T) {
	ss := NewSortedSet()
	if ss.Len() != 0 {
		t.Error("empty sorted set should have length 0")
	}
	ss.Add("a", 1)
	ss.Add("b", 2)
	if ss.Len() != 2 {
		t.Errorf("expected length 2, got %d", ss.Len())
	}
}

func TestMemoryStoreSetGet(t *testing.T) {
	store := NewMemoryStore()
	store.Set("key", NewStringEntry("value"))

	entry := store.Get("key")
	if entry == nil {
		t.Fatal("expected non-nil entry")
	}
	if entry.AsString() != "value" {
		t.Errorf("expected 'value', got '%s'", entry.AsString())
	}
}

func TestMemoryStoreGetNonExistent(t *testing.T) {
	store := NewMemoryStore()
	if store.Get("nonexistent") != nil {
		t.Error("expected nil for non-existent key")
	}
}

func TestMemoryStoreGetExpiredKey(t *testing.T) {
	store := NewMemoryStore()
	entry := NewStringEntry("value")
	entry.SetExpiry(time.Now().Add(-1 * time.Second))
	store.Set("expired", entry)

	if store.Get("expired") != nil {
		t.Error("expired key should return nil")
	}
}

func TestMemoryStoreOverwrite(t *testing.T) {
	store := NewMemoryStore()
	store.Set("key", NewStringEntry("old"))
	store.Set("key", NewStringEntry("new"))

	entry := store.Get("key")
	if entry.AsString() != "new" {
		t.Errorf("expected 'new', got '%s'", entry.AsString())
	}
}

func TestMemoryStoreDelete(t *testing.T) {
	store := NewMemoryStore()
	store.Set("a", NewStringEntry("1"))
	store.Set("b", NewStringEntry("2"))
	store.Set("c", NewStringEntry("3"))

	deleted := store.Delete("a", "b", "nonexistent")
	if deleted != 2 {
		t.Errorf("expected 2 deleted, got %d", deleted)
	}

	if store.Get("a") != nil || store.Get("b") != nil {
		t.Error("deleted keys should return nil")
	}
	if store.Get("c") == nil {
		t.Error("undeleted key should still exist")
	}
}

func TestMemoryStoreExists(t *testing.T) {
	store := NewMemoryStore()
	store.Set("key", NewStringEntry("value"))

	if !store.Exists("key") {
		t.Error("existing key should return true")
	}
	if store.Exists("nonexistent") {
		t.Error("non-existing key should return false")
	}
}

func TestMemoryStoreKeys(t *testing.T) {
	store := NewMemoryStore()
	store.Set("user:1", NewStringEntry("alice"))
	store.Set("user:2", NewStringEntry("bob"))
	store.Set("session:1", NewStringEntry("abc"))

	allKeys := store.Keys("*")
	if len(allKeys) != 3 {
		t.Errorf("expected 3 keys, got %d", len(allKeys))
	}

	userKeys := store.Keys("user:*")
	if len(userKeys) != 2 {
		t.Errorf("expected 2 user keys, got %d", len(userKeys))
	}
}

func TestMemoryStoreKeysSkipsExpired(t *testing.T) {
	store := NewMemoryStore()
	store.Set("alive", NewStringEntry("yes"))
	expired := NewStringEntry("no")
	expired.SetExpiry(time.Now().Add(-1 * time.Second))
	store.Set("dead", expired)

	keys := store.Keys("*")
	if len(keys) != 1 {
		t.Errorf("expected 1 key, got %d", len(keys))
	}
}

func TestMemoryStoreRename(t *testing.T) {
	store := NewMemoryStore()
	store.Set("old", NewStringEntry("value"))

	if !store.Rename("old", "new") {
		t.Error("rename should succeed")
	}
	if store.Get("old") != nil {
		t.Error("old key should not exist")
	}
	if store.Get("new") == nil {
		t.Error("new key should exist")
	}
}

func TestMemoryStoreRenameNonExistent(t *testing.T) {
	store := NewMemoryStore()
	if store.Rename("nonexistent", "new") {
		t.Error("rename of non-existent key should fail")
	}
}

func TestMemoryStoreType(t *testing.T) {
	store := NewMemoryStore()
	store.Set("str", NewStringEntry("value"))
	store.Set("lst", NewListEntry())
	store.Set("st", NewSetEntry())
	store.Set("hsh", NewHashEntry())
	store.Set("zst", NewSortedSetEntry())

	tests := []struct {
		key      string
		expected string
	}{
		{"str", "string"},
		{"lst", "list"},
		{"st", "set"},
		{"hsh", "hash"},
		{"zst", "zset"},
		{"nonexistent", "none"},
	}

	for _, tt := range tests {
		if store.Type(tt.key) != tt.expected {
			t.Errorf("Type(%s) = %s, want %s", tt.key, store.Type(tt.key), tt.expected)
		}
	}
}

func TestMemoryStoreSetExpiry(t *testing.T) {
	store := NewMemoryStore()
	store.Set("key", NewStringEntry("value"))

	if !store.SetExpiry("key", time.Now().Add(10*time.Second)) {
		t.Error("SetExpiry should succeed for existing key")
	}
	if store.SetExpiry("nonexistent", time.Now().Add(10*time.Second)) {
		t.Error("SetExpiry should fail for non-existent key")
	}
}

func TestMemoryStoreGetTTL(t *testing.T) {
	store := NewMemoryStore()

	if store.GetTTL("nonexistent") != -2 {
		t.Error("TTL of non-existent key should be -2")
	}

	store.Set("persistent", NewStringEntry("value"))
	if store.GetTTL("persistent") != -1 {
		t.Error("TTL of key without expiry should be -1")
	}

	store.Set("expiring", NewStringEntry("value"))
	store.SetExpiry("expiring", time.Now().Add(30*time.Second))
	ttl := store.GetTTL("expiring")
	if ttl < 28 || ttl > 30 {
		t.Errorf("expected TTL around 30, got %d", ttl)
	}
}

func TestMemoryStoreGetPTTL(t *testing.T) {
	store := NewMemoryStore()
	store.Set("key", NewStringEntry("value"))
	store.SetExpiry("key", time.Now().Add(5*time.Second))

	pttl := store.GetPTTL("key")
	if pttl < 4000 || pttl > 5000 {
		t.Errorf("expected PTTL around 5000ms, got %d", pttl)
	}

	if store.GetPTTL("nonexistent") != -2 {
		t.Error("PTTL of non-existent key should be -2")
	}
}

func TestMemoryStoreSelectDB(t *testing.T) {
	store := NewMemoryStore()

	if !store.SelectDB(5) {
		t.Error("SelectDB(5) should succeed")
	}
	if store.CurrentDB() != 5 {
		t.Errorf("expected DB 5, got %d", store.CurrentDB())
	}

	if store.SelectDB(-1) {
		t.Error("SelectDB(-1) should fail")
	}
	if store.SelectDB(16) {
		t.Error("SelectDB(16) should fail")
	}
}

func TestMemoryStoreDBIsolation(t *testing.T) {
	store := NewMemoryStore()

	store.SelectDB(0)
	store.Set("key", NewStringEntry("db0"))

	store.SelectDB(1)
	store.Set("key", NewStringEntry("db1"))

	store.SelectDB(0)
	entry := store.Get("key")
	if entry.AsString() != "db0" {
		t.Errorf("DB 0 should have 'db0', got '%s'", entry.AsString())
	}

	store.SelectDB(1)
	entry = store.Get("key")
	if entry.AsString() != "db1" {
		t.Errorf("DB 1 should have 'db1', got '%s'", entry.AsString())
	}
}

func TestMemoryStoreDBSize(t *testing.T) {
	store := NewMemoryStore()
	store.Set("a", NewStringEntry("1"))
	store.Set("b", NewStringEntry("2"))

	if store.DBSize() != 2 {
		t.Errorf("expected DBSize 2, got %d", store.DBSize())
	}
}

func TestMemoryStoreDBSizeExcludesExpired(t *testing.T) {
	store := NewMemoryStore()
	store.Set("alive", NewStringEntry("yes"))
	expired := NewStringEntry("no")
	expired.SetExpiry(time.Now().Add(-1 * time.Second))
	store.Set("dead", expired)

	if store.DBSize() != 1 {
		t.Errorf("expected DBSize 1 (excluding expired), got %d", store.DBSize())
	}
}

func TestMemoryStoreFlushDB(t *testing.T) {
	store := NewMemoryStore()
	store.Set("a", NewStringEntry("1"))
	store.Set("b", NewStringEntry("2"))
	store.FlushDB()

	if store.DBSize() != 0 {
		t.Error("FlushDB should remove all keys")
	}
}

func TestMemoryStoreFlushDBIsolation(t *testing.T) {
	store := NewMemoryStore()

	store.SelectDB(0)
	store.Set("key0", NewStringEntry("val"))

	store.SelectDB(1)
	store.Set("key1", NewStringEntry("val"))

	store.SelectDB(0)
	store.FlushDB()

	if store.DBSize() != 0 {
		t.Error("DB 0 should be flushed")
	}

	store.SelectDB(1)
	if store.DBSize() != 1 {
		t.Error("DB 1 should not be affected by FlushDB on DB 0")
	}
}

func TestMemoryStoreGetAllEntries(t *testing.T) {
	store := NewMemoryStore()
	store.Set("a", NewStringEntry("1"))
	store.Set("b", NewStringEntry("2"))

	expired := NewStringEntry("3")
	expired.SetExpiry(time.Now().Add(-1 * time.Second))
	store.Set("expired", expired)

	entries := store.GetAllEntries()
	if len(entries) != 2 {
		t.Errorf("expected 2 entries (excluding expired), got %d", len(entries))
	}
}

func TestMemoryStoreKeyCount(t *testing.T) {
	store := NewMemoryStore()

	store.SelectDB(0)
	store.Set("a", NewStringEntry("1"))
	store.Set("b", NewStringEntry("2"))

	store.SelectDB(1)
	store.Set("c", NewStringEntry("3"))

	if store.KeyCount() != 3 {
		t.Errorf("expected KeyCount 3, got %d", store.KeyCount())
	}
}

func TestExpirationManagerSweep(t *testing.T) {
	store := NewMemoryStore()

	alive := NewStringEntry("alive")
	store.Set("alive", alive)

	expired := NewStringEntry("expired")
	expired.SetExpiry(time.Now().Add(-1 * time.Second))
	store.Set("expired", expired)

	manager := NewExpirationManager(store, 50*time.Millisecond)
	manager.Start()
	defer manager.Stop()

	time.Sleep(200 * time.Millisecond)

	store.locks[0].RLock()
	_, existsExpired := store.databases[0]["expired"]
	_, existsAlive := store.databases[0]["alive"]
	store.locks[0].RUnlock()

	if existsExpired {
		t.Error("expired key should have been swept")
	}
	if !existsAlive {
		t.Error("alive key should still exist")
	}
}

func TestMatchesPattern(t *testing.T) {
	tests := []struct {
		pattern  string
		key      string
		expected bool
	}{
		{"*", "anything", true},
		{"user:*", "user:123", true},
		{"user:*", "session:123", false},
		{"h?llo", "hello", true},
		{"h?llo", "hallo", true},
		{"h?llo", "hllo", false},
	}

	for _, tt := range tests {
		result := matchesPattern(tt.pattern, tt.key)
		if result != tt.expected {
			t.Errorf("matchesPattern(%q, %q) = %v, want %v", tt.pattern, tt.key, result, tt.expected)
		}
	}
}
