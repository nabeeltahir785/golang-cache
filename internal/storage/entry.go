package storage

import (
	"time"
)

type DataType int

const (
	TypeString    DataType = iota
	TypeList
	TypeSet
	TypeHash
	TypeSortedSet
)

func (dt DataType) String() string {
	switch dt {
	case TypeString:
		return "string"
	case TypeList:
		return "list"
	case TypeSet:
		return "set"
	case TypeHash:
		return "hash"
	case TypeSortedSet:
		return "zset"
	default:
		return "none"
	}
}

type Entry struct {
	Value     interface{}
	DataType  DataType
	ExpiresAt *time.Time
}

func (e *Entry) IsExpired() bool {
	if e.ExpiresAt == nil {
		return false
	}
	return time.Now().After(*e.ExpiresAt)
}

func (e *Entry) SetExpiry(expiresAt time.Time) {
	if expiresAt.IsZero() {
		e.ExpiresAt = nil
		return
	}
	e.ExpiresAt = &expiresAt
}

func (e *Entry) ClearExpiry() {
	e.ExpiresAt = nil
}

func (e *Entry) TTL() time.Duration {
	if e.ExpiresAt == nil {
		return -1
	}
	remaining := time.Until(*e.ExpiresAt)
	if remaining <= 0 {
		return -2
	}
	return remaining
}

func (e *Entry) AsString() string {
	return e.Value.(string)
}

func (e *Entry) AsList() []string {
	return e.Value.([]string)
}

func (e *Entry) AsSet() map[string]struct{} {
	return e.Value.(map[string]struct{})
}

func (e *Entry) AsHash() map[string]string {
	return e.Value.(map[string]string)
}

func (e *Entry) AsSortedSet() *SortedSet {
	return e.Value.(*SortedSet)
}

func NewStringEntry(value string) *Entry {
	return &Entry{Value: value, DataType: TypeString}
}

func NewListEntry() *Entry {
	return &Entry{Value: []string{}, DataType: TypeList}
}

func NewSetEntry() *Entry {
	return &Entry{Value: make(map[string]struct{}), DataType: TypeSet}
}

func NewHashEntry() *Entry {
	return &Entry{Value: make(map[string]string), DataType: TypeHash}
}

func NewSortedSetEntry() *Entry {
	return &Entry{Value: NewSortedSet(), DataType: TypeSortedSet}
}

type SortedSetMember struct {
	Member string
	Score  float64
}

type SortedSet struct {
	Members map[string]float64
}

func NewSortedSet() *SortedSet {
	return &SortedSet{
		Members: make(map[string]float64),
	}
}

func (ss *SortedSet) Add(member string, score float64) bool {
	_, exists := ss.Members[member]
	ss.Members[member] = score
	return !exists
}

func (ss *SortedSet) Remove(member string) bool {
	_, exists := ss.Members[member]
	if exists {
		delete(ss.Members, member)
	}
	return exists
}

func (ss *SortedSet) Score(member string) (float64, bool) {
	score, exists := ss.Members[member]
	return score, exists
}

func (ss *SortedSet) Len() int {
	return len(ss.Members)
}
