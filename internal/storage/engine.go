package storage

import "time"

type Engine interface {
	Get(key string) *Entry
	Set(key string, entry *Entry)
	Delete(keys ...string) int64
	Exists(key string) bool
	Keys(pattern string) []string
	Rename(oldKey, newKey string) bool
	Type(key string) string

	SetExpiry(key string, expiresAt time.Time) bool
	GetTTL(key string) int64
	GetPTTL(key string) int64

	SelectDB(index int) bool
	CurrentDB() int
	DBSize() int64
	FlushDB()

	GetAllEntries() map[string]*Entry
	KeyCount() int64
}
