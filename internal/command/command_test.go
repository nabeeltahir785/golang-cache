package command

import (
	"bytes"
	"testing"

	"github.com/muhammadnabeelmehmood/redis-clone-golang/internal/persistence"
	"github.com/muhammadnabeelmehmood/redis-clone-golang/internal/protocol"
	"github.com/muhammadnabeelmehmood/redis-clone-golang/internal/pubsub"
	"github.com/muhammadnabeelmehmood/redis-clone-golang/internal/storage"
)

func newTestContext() *Context {
	var buf bytes.Buffer
	aof, _ := persistence.NewAOF("", false)
	return &Context{
		Store:    storage.NewMemoryStore(),
		PubSub:   pubsub.NewBroker(),
		AOF:      aof,
		Writer:   protocol.NewWriter(&buf),
		ClientID: "test-client",
	}
}

func execCmd(ctx *Context, args ...string) *protocol.RESPValue {
	registry := NewRegistry()
	return registry.Execute(ctx, args)
}

func assertOK(t *testing.T, result *protocol.RESPValue) {
	t.Helper()
	if result.Type != protocol.SimpleString || result.Str != "OK" {
		t.Errorf("expected +OK, got type=%v str=%s", result.Type, result.Str)
	}
}

func assertInteger(t *testing.T, result *protocol.RESPValue, expected int64) {
	t.Helper()
	if result.Type != protocol.Integer {
		t.Errorf("expected Integer type, got %v (str=%s)", result.Type, result.Str)
		return
	}
	if result.Num != expected {
		t.Errorf("expected integer %d, got %d", expected, result.Num)
	}
}

func assertBulkString(t *testing.T, result *protocol.RESPValue, expected string) {
	t.Helper()
	if result.Type != protocol.BulkString {
		t.Errorf("expected BulkString type, got %v", result.Type)
		return
	}
	if result.Str != expected {
		t.Errorf("expected '%s', got '%s'", expected, result.Str)
	}
}

func assertNull(t *testing.T, result *protocol.RESPValue) {
	t.Helper()
	if !result.IsNull {
		t.Errorf("expected null, got type=%v str=%s num=%d", result.Type, result.Str, result.Num)
	}
}

func assertError(t *testing.T, result *protocol.RESPValue) {
	t.Helper()
	if result.Type != protocol.Error {
		t.Errorf("expected Error type, got %v str=%s", result.Type, result.Str)
	}
}

func assertArrayLen(t *testing.T, result *protocol.RESPValue, expectedLen int) {
	t.Helper()
	if result.Type != protocol.Array {
		t.Errorf("expected Array type, got %v", result.Type)
		return
	}
	if len(result.Array) != expectedLen {
		t.Errorf("expected array length %d, got %d", expectedLen, len(result.Array))
	}
}

func TestPing(t *testing.T) {
	ctx := newTestContext()

	result := execCmd(ctx, "PING")
	if result.Str != "PONG" {
		t.Errorf("expected PONG, got %s", result.Str)
	}
}

func TestPingWithMessage(t *testing.T) {
	ctx := newTestContext()
	result := execCmd(ctx, "PING", "hello")
	assertBulkString(t, result, "hello")
}

func TestEcho(t *testing.T) {
	ctx := newTestContext()
	result := execCmd(ctx, "ECHO", "test message")
	assertBulkString(t, result, "test message")
}

func TestSetAndGet(t *testing.T) {
	ctx := newTestContext()

	assertOK(t, execCmd(ctx, "SET", "key", "value"))
	assertBulkString(t, execCmd(ctx, "GET", "key"), "value")
}

func TestGetNonExistent(t *testing.T) {
	ctx := newTestContext()
	assertNull(t, execCmd(ctx, "GET", "nonexistent"))
}

func TestSetOverwrite(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "SET", "key", "old")
	execCmd(ctx, "SET", "key", "new")
	assertBulkString(t, execCmd(ctx, "GET", "key"), "new")
}

func TestSetEX(t *testing.T) {
	ctx := newTestContext()
	assertOK(t, execCmd(ctx, "SET", "key", "value", "EX", "60"))

	ttl := execCmd(ctx, "TTL", "key")
	if ttl.Num < 58 || ttl.Num > 60 {
		t.Errorf("expected TTL around 60, got %d", ttl.Num)
	}
}

func TestSetPX(t *testing.T) {
	ctx := newTestContext()
	assertOK(t, execCmd(ctx, "SET", "key", "value", "PX", "5000"))

	pttl := execCmd(ctx, "PTTL", "key")
	if pttl.Num < 4000 || pttl.Num > 5000 {
		t.Errorf("expected PTTL around 5000, got %d", pttl.Num)
	}
}

func TestSetNX(t *testing.T) {
	ctx := newTestContext()
	assertOK(t, execCmd(ctx, "SET", "key", "first", "NX"))
	assertNull(t, execCmd(ctx, "SET", "key", "second", "NX"))
	assertBulkString(t, execCmd(ctx, "GET", "key"), "first")
}

func TestSetXX(t *testing.T) {
	ctx := newTestContext()
	assertNull(t, execCmd(ctx, "SET", "key", "value", "XX"))

	execCmd(ctx, "SET", "key", "old")
	assertOK(t, execCmd(ctx, "SET", "key", "new", "XX"))
	assertBulkString(t, execCmd(ctx, "GET", "key"), "new")
}

func TestSetInvalidEX(t *testing.T) {
	ctx := newTestContext()
	assertError(t, execCmd(ctx, "SET", "key", "value", "EX", "notanumber"))
}

func TestSetInvalidPX(t *testing.T) {
	ctx := newTestContext()
	assertError(t, execCmd(ctx, "SET", "key", "value", "PX", "-5"))
}

func TestSetSyntaxError(t *testing.T) {
	ctx := newTestContext()
	assertError(t, execCmd(ctx, "SET", "key", "value", "INVALID"))
}

func TestSetEXMissingArg(t *testing.T) {
	ctx := newTestContext()
	assertError(t, execCmd(ctx, "SET", "key", "value", "EX"))
}

func TestMSetMGet(t *testing.T) {
	ctx := newTestContext()
	assertOK(t, execCmd(ctx, "MSET", "k1", "v1", "k2", "v2", "k3", "v3"))
	result := execCmd(ctx, "MGET", "k1", "k2", "k3", "nonexistent")

	assertArrayLen(t, result, 4)
	assertBulkString(t, result.Array[0], "v1")
	assertBulkString(t, result.Array[1], "v2")
	assertBulkString(t, result.Array[2], "v3")
	assertNull(t, result.Array[3])
}

func TestMSetOddArgs(t *testing.T) {
	ctx := newTestContext()
	assertError(t, execCmd(ctx, "MSET", "k1", "v1", "k2"))
}

func TestIncr(t *testing.T) {
	ctx := newTestContext()
	assertInteger(t, execCmd(ctx, "INCR", "counter"), 1)
	assertInteger(t, execCmd(ctx, "INCR", "counter"), 2)
	assertInteger(t, execCmd(ctx, "INCR", "counter"), 3)
}

func TestIncrExistingValue(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "SET", "counter", "10")
	assertInteger(t, execCmd(ctx, "INCR", "counter"), 11)
}

func TestIncrNonInteger(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "SET", "key", "notanumber")
	assertError(t, execCmd(ctx, "INCR", "key"))
}

func TestDecr(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "SET", "counter", "10")
	assertInteger(t, execCmd(ctx, "DECR", "counter"), 9)
	assertInteger(t, execCmd(ctx, "DECR", "counter"), 8)
}

func TestDecrFromZero(t *testing.T) {
	ctx := newTestContext()
	assertInteger(t, execCmd(ctx, "DECR", "counter"), -1)
}

func TestIncrBy(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "SET", "counter", "10")
	assertInteger(t, execCmd(ctx, "INCRBY", "counter", "5"), 15)
}

func TestIncrByInvalidIncrement(t *testing.T) {
	ctx := newTestContext()
	assertError(t, execCmd(ctx, "INCRBY", "counter", "abc"))
}

func TestDecrBy(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "SET", "counter", "10")
	assertInteger(t, execCmd(ctx, "DECRBY", "counter", "3"), 7)
}

func TestDecrByInvalidDecrement(t *testing.T) {
	ctx := newTestContext()
	assertError(t, execCmd(ctx, "DECRBY", "counter", "abc"))
}

func TestIncrWrongType(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "LPUSH", "mylist", "a")
	assertError(t, execCmd(ctx, "INCR", "mylist"))
}

func TestAppend(t *testing.T) {
	ctx := newTestContext()
	assertInteger(t, execCmd(ctx, "APPEND", "key", "hello"), 5)
	assertInteger(t, execCmd(ctx, "APPEND", "key", " world"), 11)
	assertBulkString(t, execCmd(ctx, "GET", "key"), "hello world")
}

func TestAppendWrongType(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "LPUSH", "mylist", "a")
	assertError(t, execCmd(ctx, "APPEND", "mylist", "b"))
}

func TestStrlen(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "SET", "key", "hello")
	assertInteger(t, execCmd(ctx, "STRLEN", "key"), 5)
}

func TestStrlenNonExistent(t *testing.T) {
	ctx := newTestContext()
	assertInteger(t, execCmd(ctx, "STRLEN", "nonexistent"), 0)
}

func TestStrlenWrongType(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "LPUSH", "mylist", "a")
	assertError(t, execCmd(ctx, "STRLEN", "mylist"))
}

func TestGetWrongType(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "LPUSH", "mylist", "a")
	assertError(t, execCmd(ctx, "GET", "mylist"))
}

func TestDel(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "SET", "a", "1")
	execCmd(ctx, "SET", "b", "2")

	assertInteger(t, execCmd(ctx, "DEL", "a", "b", "c"), 2)
	assertNull(t, execCmd(ctx, "GET", "a"))
}

func TestExists(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "SET", "key", "value")

	assertInteger(t, execCmd(ctx, "EXISTS", "key"), 1)
	assertInteger(t, execCmd(ctx, "EXISTS", "nonexistent"), 0)
}

func TestExpire(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "SET", "key", "value")

	assertInteger(t, execCmd(ctx, "EXPIRE", "key", "60"), 1)
	assertInteger(t, execCmd(ctx, "EXPIRE", "nonexistent", "60"), 0)
}

func TestExpireInvalidSeconds(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "SET", "key", "value")
	assertError(t, execCmd(ctx, "EXPIRE", "key", "notanumber"))
}

func TestPExpire(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "SET", "key", "value")
	assertInteger(t, execCmd(ctx, "PEXPIRE", "key", "5000"), 1)
}

func TestPExpireInvalid(t *testing.T) {
	ctx := newTestContext()
	assertError(t, execCmd(ctx, "PEXPIRE", "key", "abc"))
}

func TestTTL(t *testing.T) {
	ctx := newTestContext()

	assertInteger(t, execCmd(ctx, "TTL", "nonexistent"), -2)

	execCmd(ctx, "SET", "persistent", "val")
	assertInteger(t, execCmd(ctx, "TTL", "persistent"), -1)

	execCmd(ctx, "SET", "expiring", "val")
	execCmd(ctx, "EXPIRE", "expiring", "30")
	ttl := execCmd(ctx, "TTL", "expiring")
	if ttl.Num < 28 || ttl.Num > 30 {
		t.Errorf("expected TTL around 30, got %d", ttl.Num)
	}
}

func TestPTTL(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "SET", "key", "value")
	execCmd(ctx, "PEXPIRE", "key", "5000")

	pttl := execCmd(ctx, "PTTL", "key")
	if pttl.Num < 4000 || pttl.Num > 5000 {
		t.Errorf("expected PTTL around 5000, got %d", pttl.Num)
	}
}

func TestType(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "SET", "str", "val")
	execCmd(ctx, "LPUSH", "lst", "a")
	execCmd(ctx, "SADD", "st", "a")
	execCmd(ctx, "HSET", "hsh", "f", "v")
	execCmd(ctx, "ZADD", "zst", "1", "a")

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
		result := execCmd(ctx, "TYPE", tt.key)
		if result.Str != tt.expected {
			t.Errorf("TYPE %s = %s, want %s", tt.key, result.Str, tt.expected)
		}
	}
}

func TestKeys(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "SET", "user:1", "alice")
	execCmd(ctx, "SET", "user:2", "bob")
	execCmd(ctx, "SET", "session:1", "abc")

	result := execCmd(ctx, "KEYS", "*")
	assertArrayLen(t, result, 3)

	result = execCmd(ctx, "KEYS", "user:*")
	assertArrayLen(t, result, 2)
}

func TestRename(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "SET", "old", "value")

	assertOK(t, execCmd(ctx, "RENAME", "old", "new"))
	assertNull(t, execCmd(ctx, "GET", "old"))
	assertBulkString(t, execCmd(ctx, "GET", "new"), "value")
}

func TestRenameNonExistent(t *testing.T) {
	ctx := newTestContext()
	assertError(t, execCmd(ctx, "RENAME", "nonexistent", "new"))
}

func TestPersist(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "SET", "key", "value")
	execCmd(ctx, "EXPIRE", "key", "60")

	assertInteger(t, execCmd(ctx, "PERSIST", "key"), 1)
	assertInteger(t, execCmd(ctx, "TTL", "key"), -1)
}

func TestPersistNoExpiry(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "SET", "key", "value")
	assertInteger(t, execCmd(ctx, "PERSIST", "key"), 0)
}

func TestPersistNonExistent(t *testing.T) {
	ctx := newTestContext()
	assertInteger(t, execCmd(ctx, "PERSIST", "nonexistent"), 0)
}

func TestSelect(t *testing.T) {
	ctx := newTestContext()
	assertOK(t, execCmd(ctx, "SELECT", "5"))
}

func TestSelectOutOfRange(t *testing.T) {
	ctx := newTestContext()
	assertError(t, execCmd(ctx, "SELECT", "99"))
}

func TestSelectInvalidIndex(t *testing.T) {
	ctx := newTestContext()
	assertError(t, execCmd(ctx, "SELECT", "abc"))
}

func TestDBSize(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "SET", "a", "1")
	execCmd(ctx, "SET", "b", "2")
	assertInteger(t, execCmd(ctx, "DBSIZE"), 2)
}

func TestFlushDB(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "SET", "a", "1")
	execCmd(ctx, "SET", "b", "2")
	assertOK(t, execCmd(ctx, "FLUSHDB"))
	assertInteger(t, execCmd(ctx, "DBSIZE"), 0)
}

func TestLPush(t *testing.T) {
	ctx := newTestContext()
	assertInteger(t, execCmd(ctx, "LPUSH", "list", "a"), 1)
	assertInteger(t, execCmd(ctx, "LPUSH", "list", "b", "c"), 3)
}

func TestRPush(t *testing.T) {
	ctx := newTestContext()
	assertInteger(t, execCmd(ctx, "RPUSH", "list", "a"), 1)
	assertInteger(t, execCmd(ctx, "RPUSH", "list", "b", "c"), 3)
}

func TestLPushWrongType(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "SET", "str", "value")
	assertError(t, execCmd(ctx, "LPUSH", "str", "a"))
}

func TestRPushWrongType(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "SET", "str", "value")
	assertError(t, execCmd(ctx, "RPUSH", "str", "a"))
}

func TestLPop(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "RPUSH", "list", "a", "b", "c")
	assertBulkString(t, execCmd(ctx, "LPOP", "list"), "a")
	assertBulkString(t, execCmd(ctx, "LPOP", "list"), "b")
}

func TestLPopEmpty(t *testing.T) {
	ctx := newTestContext()
	assertNull(t, execCmd(ctx, "LPOP", "nonexistent"))
}

func TestLPopLastElement(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "RPUSH", "list", "only")
	execCmd(ctx, "LPOP", "list")
	assertInteger(t, execCmd(ctx, "EXISTS", "list"), 0)
}

func TestLPopWrongType(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "SET", "str", "value")
	assertError(t, execCmd(ctx, "LPOP", "str"))
}

func TestRPop(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "RPUSH", "list", "a", "b", "c")
	assertBulkString(t, execCmd(ctx, "RPOP", "list"), "c")
}

func TestRPopEmpty(t *testing.T) {
	ctx := newTestContext()
	assertNull(t, execCmd(ctx, "RPOP", "nonexistent"))
}

func TestRPopLastElement(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "RPUSH", "list", "only")
	execCmd(ctx, "RPOP", "list")
	assertInteger(t, execCmd(ctx, "EXISTS", "list"), 0)
}

func TestRPopWrongType(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "SET", "str", "value")
	assertError(t, execCmd(ctx, "RPOP", "str"))
}

func TestLLen(t *testing.T) {
	ctx := newTestContext()
	assertInteger(t, execCmd(ctx, "LLEN", "nonexistent"), 0)

	execCmd(ctx, "RPUSH", "list", "a", "b", "c")
	assertInteger(t, execCmd(ctx, "LLEN", "list"), 3)
}

func TestLLenWrongType(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "SET", "str", "value")
	assertError(t, execCmd(ctx, "LLEN", "str"))
}

func TestLRange(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "RPUSH", "list", "a", "b", "c", "d", "e")

	result := execCmd(ctx, "LRANGE", "list", "0", "-1")
	assertArrayLen(t, result, 5)

	result = execCmd(ctx, "LRANGE", "list", "1", "3")
	assertArrayLen(t, result, 3)
	assertBulkString(t, result.Array[0], "b")
	assertBulkString(t, result.Array[2], "d")
}

func TestLRangeNegativeIndices(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "RPUSH", "list", "a", "b", "c")

	result := execCmd(ctx, "LRANGE", "list", "-2", "-1")
	assertArrayLen(t, result, 2)
	assertBulkString(t, result.Array[0], "b")
	assertBulkString(t, result.Array[1], "c")
}

func TestLRangeOutOfBounds(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "RPUSH", "list", "a", "b")

	result := execCmd(ctx, "LRANGE", "list", "0", "100")
	assertArrayLen(t, result, 2)

	result = execCmd(ctx, "LRANGE", "list", "5", "10")
	assertArrayLen(t, result, 0)
}

func TestLRangeNonExistent(t *testing.T) {
	ctx := newTestContext()
	result := execCmd(ctx, "LRANGE", "nonexistent", "0", "-1")
	assertArrayLen(t, result, 0)
}

func TestLRangeInvalidIndex(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "RPUSH", "list", "a")
	assertError(t, execCmd(ctx, "LRANGE", "list", "abc", "0"))
	assertError(t, execCmd(ctx, "LRANGE", "list", "0", "abc"))
}

func TestLRangeWrongType(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "SET", "str", "value")
	assertError(t, execCmd(ctx, "LRANGE", "str", "0", "-1"))
}

func TestLIndex(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "RPUSH", "list", "a", "b", "c")

	assertBulkString(t, execCmd(ctx, "LINDEX", "list", "0"), "a")
	assertBulkString(t, execCmd(ctx, "LINDEX", "list", "2"), "c")
	assertBulkString(t, execCmd(ctx, "LINDEX", "list", "-1"), "c")
	assertNull(t, execCmd(ctx, "LINDEX", "list", "10"))
}

func TestLIndexNonExistent(t *testing.T) {
	ctx := newTestContext()
	assertNull(t, execCmd(ctx, "LINDEX", "nonexistent", "0"))
}

func TestLIndexWrongType(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "SET", "str", "value")
	assertError(t, execCmd(ctx, "LINDEX", "str", "0"))
}

func TestLIndexInvalidIndex(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "RPUSH", "list", "a")
	assertError(t, execCmd(ctx, "LINDEX", "list", "abc"))
}

func TestSAdd(t *testing.T) {
	ctx := newTestContext()
	assertInteger(t, execCmd(ctx, "SADD", "set", "a", "b", "c"), 3)
	assertInteger(t, execCmd(ctx, "SADD", "set", "a", "d"), 1)
}

func TestSAddWrongType(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "SET", "str", "value")
	assertError(t, execCmd(ctx, "SADD", "str", "a"))
}

func TestSRem(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "SADD", "set", "a", "b", "c")
	assertInteger(t, execCmd(ctx, "SREM", "set", "a", "nonexistent"), 1)
}

func TestSRemNonExistent(t *testing.T) {
	ctx := newTestContext()
	assertInteger(t, execCmd(ctx, "SREM", "nonexistent", "a"), 0)
}

func TestSRemCleansEmpty(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "SADD", "set", "a")
	execCmd(ctx, "SREM", "set", "a")
	assertInteger(t, execCmd(ctx, "EXISTS", "set"), 0)
}

func TestSRemWrongType(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "SET", "str", "value")
	assertError(t, execCmd(ctx, "SREM", "str", "a"))
}

func TestSIsMember(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "SADD", "set", "a", "b")
	assertInteger(t, execCmd(ctx, "SISMEMBER", "set", "a"), 1)
	assertInteger(t, execCmd(ctx, "SISMEMBER", "set", "c"), 0)
	assertInteger(t, execCmd(ctx, "SISMEMBER", "nonexistent", "a"), 0)
}

func TestSIsMemberWrongType(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "SET", "str", "value")
	assertError(t, execCmd(ctx, "SISMEMBER", "str", "a"))
}

func TestSMembers(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "SADD", "set", "a", "b", "c")
	result := execCmd(ctx, "SMEMBERS", "set")
	assertArrayLen(t, result, 3)
}

func TestSMembersNonExistent(t *testing.T) {
	ctx := newTestContext()
	result := execCmd(ctx, "SMEMBERS", "nonexistent")
	assertArrayLen(t, result, 0)
}

func TestSMembersWrongType(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "SET", "str", "value")
	assertError(t, execCmd(ctx, "SMEMBERS", "str"))
}

func TestSCard(t *testing.T) {
	ctx := newTestContext()
	assertInteger(t, execCmd(ctx, "SCARD", "nonexistent"), 0)

	execCmd(ctx, "SADD", "set", "a", "b", "c")
	assertInteger(t, execCmd(ctx, "SCARD", "set"), 3)
}

func TestSCardWrongType(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "SET", "str", "value")
	assertError(t, execCmd(ctx, "SCARD", "str"))
}

func TestSUnion(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "SADD", "s1", "a", "b")
	execCmd(ctx, "SADD", "s2", "b", "c")

	result := execCmd(ctx, "SUNION", "s1", "s2")
	assertArrayLen(t, result, 3)
}

func TestSInter(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "SADD", "s1", "a", "b", "c")
	execCmd(ctx, "SADD", "s2", "b", "c", "d")

	result := execCmd(ctx, "SINTER", "s1", "s2")
	assertArrayLen(t, result, 2)
}

func TestSInterEmptyResult(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "SADD", "s1", "a")
	execCmd(ctx, "SADD", "s2", "b")

	result := execCmd(ctx, "SINTER", "s1", "s2")
	assertArrayLen(t, result, 0)
}

func TestSInterNonExistentKey(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "SADD", "s1", "a", "b")

	result := execCmd(ctx, "SINTER", "s1", "nonexistent")
	assertArrayLen(t, result, 0)
}

func TestSDiff(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "SADD", "s1", "a", "b", "c")
	execCmd(ctx, "SADD", "s2", "b", "c", "d")

	result := execCmd(ctx, "SDIFF", "s1", "s2")
	assertArrayLen(t, result, 1)
	assertBulkString(t, result.Array[0], "a")
}

func TestHSet(t *testing.T) {
	ctx := newTestContext()
	assertInteger(t, execCmd(ctx, "HSET", "hash", "f1", "v1", "f2", "v2"), 2)
	assertInteger(t, execCmd(ctx, "HSET", "hash", "f1", "updated"), 0)
}

func TestHSetOddArgs(t *testing.T) {
	ctx := newTestContext()
	assertError(t, execCmd(ctx, "HSET", "hash", "f1"))
}

func TestHSetWrongType(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "SET", "str", "value")
	assertError(t, execCmd(ctx, "HSET", "str", "f", "v"))
}

func TestHGet(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "HSET", "hash", "name", "Alice")
	assertBulkString(t, execCmd(ctx, "HGET", "hash", "name"), "Alice")
	assertNull(t, execCmd(ctx, "HGET", "hash", "nonexistent"))
	assertNull(t, execCmd(ctx, "HGET", "nonexistent", "field"))
}

func TestHGetWrongType(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "SET", "str", "value")
	assertError(t, execCmd(ctx, "HGET", "str", "field"))
}

func TestHDel(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "HSET", "hash", "f1", "v1", "f2", "v2")
	assertInteger(t, execCmd(ctx, "HDEL", "hash", "f1", "nonexistent"), 1)
}

func TestHDelNonExistent(t *testing.T) {
	ctx := newTestContext()
	assertInteger(t, execCmd(ctx, "HDEL", "nonexistent", "f1"), 0)
}

func TestHDelCleansEmpty(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "HSET", "hash", "f1", "v1")
	execCmd(ctx, "HDEL", "hash", "f1")
	assertInteger(t, execCmd(ctx, "EXISTS", "hash"), 0)
}

func TestHDelWrongType(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "SET", "str", "value")
	assertError(t, execCmd(ctx, "HDEL", "str", "f1"))
}

func TestHExists(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "HSET", "hash", "name", "Alice")
	assertInteger(t, execCmd(ctx, "HEXISTS", "hash", "name"), 1)
	assertInteger(t, execCmd(ctx, "HEXISTS", "hash", "age"), 0)
	assertInteger(t, execCmd(ctx, "HEXISTS", "nonexistent", "f"), 0)
}

func TestHExistsWrongType(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "SET", "str", "value")
	assertError(t, execCmd(ctx, "HEXISTS", "str", "f"))
}

func TestHGetAll(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "HSET", "hash", "name", "Alice", "age", "30")
	result := execCmd(ctx, "HGETALL", "hash")
	assertArrayLen(t, result, 4)
}

func TestHGetAllNonExistent(t *testing.T) {
	ctx := newTestContext()
	result := execCmd(ctx, "HGETALL", "nonexistent")
	assertArrayLen(t, result, 0)
}

func TestHGetAllWrongType(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "SET", "str", "value")
	assertError(t, execCmd(ctx, "HGETALL", "str"))
}

func TestHLen(t *testing.T) {
	ctx := newTestContext()
	assertInteger(t, execCmd(ctx, "HLEN", "nonexistent"), 0)

	execCmd(ctx, "HSET", "hash", "f1", "v1", "f2", "v2")
	assertInteger(t, execCmd(ctx, "HLEN", "hash"), 2)
}

func TestHLenWrongType(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "SET", "str", "value")
	assertError(t, execCmd(ctx, "HLEN", "str"))
}

func TestHKeys(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "HSET", "hash", "name", "Alice", "age", "30")
	result := execCmd(ctx, "HKEYS", "hash")
	assertArrayLen(t, result, 2)
}

func TestHKeysNonExistent(t *testing.T) {
	ctx := newTestContext()
	result := execCmd(ctx, "HKEYS", "nonexistent")
	assertArrayLen(t, result, 0)
}

func TestHKeysWrongType(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "SET", "str", "value")
	assertError(t, execCmd(ctx, "HKEYS", "str"))
}

func TestHVals(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "HSET", "hash", "name", "Alice", "age", "30")
	result := execCmd(ctx, "HVALS", "hash")
	assertArrayLen(t, result, 2)
}

func TestHValsNonExistent(t *testing.T) {
	ctx := newTestContext()
	result := execCmd(ctx, "HVALS", "nonexistent")
	assertArrayLen(t, result, 0)
}

func TestHValsWrongType(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "SET", "str", "value")
	assertError(t, execCmd(ctx, "HVALS", "str"))
}

func TestZAdd(t *testing.T) {
	ctx := newTestContext()
	assertInteger(t, execCmd(ctx, "ZADD", "zset", "100", "alice", "200", "bob"), 2)
	assertInteger(t, execCmd(ctx, "ZADD", "zset", "150", "alice"), 0)
}

func TestZAddOddArgs(t *testing.T) {
	ctx := newTestContext()
	assertError(t, execCmd(ctx, "ZADD", "zset", "100"))
}

func TestZAddInvalidScore(t *testing.T) {
	ctx := newTestContext()
	assertError(t, execCmd(ctx, "ZADD", "zset", "notanumber", "member"))
}

func TestZAddWrongType(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "SET", "str", "value")
	assertError(t, execCmd(ctx, "ZADD", "str", "1", "m"))
}

func TestZRem(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "ZADD", "zset", "1", "a", "2", "b")
	assertInteger(t, execCmd(ctx, "ZREM", "zset", "a", "nonexistent"), 1)
}

func TestZRemNonExistent(t *testing.T) {
	ctx := newTestContext()
	assertInteger(t, execCmd(ctx, "ZREM", "nonexistent", "a"), 0)
}

func TestZRemCleansEmpty(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "ZADD", "zset", "1", "a")
	execCmd(ctx, "ZREM", "zset", "a")
	assertInteger(t, execCmd(ctx, "EXISTS", "zset"), 0)
}

func TestZRemWrongType(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "SET", "str", "value")
	assertError(t, execCmd(ctx, "ZREM", "str", "a"))
}

func TestZScore(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "ZADD", "zset", "42.5", "member")
	assertBulkString(t, execCmd(ctx, "ZSCORE", "zset", "member"), "42.5")
	assertNull(t, execCmd(ctx, "ZSCORE", "zset", "nonexistent"))
	assertNull(t, execCmd(ctx, "ZSCORE", "nonexistent", "m"))
}

func TestZScoreWrongType(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "SET", "str", "value")
	assertError(t, execCmd(ctx, "ZSCORE", "str", "m"))
}

func TestZRank(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "ZADD", "zset", "100", "alice", "200", "bob", "150", "charlie")

	assertInteger(t, execCmd(ctx, "ZRANK", "zset", "alice"), 0)
	assertInteger(t, execCmd(ctx, "ZRANK", "zset", "charlie"), 1)
	assertInteger(t, execCmd(ctx, "ZRANK", "zset", "bob"), 2)
	assertNull(t, execCmd(ctx, "ZRANK", "zset", "nonexistent"))
}

func TestZRankNonExistent(t *testing.T) {
	ctx := newTestContext()
	assertNull(t, execCmd(ctx, "ZRANK", "nonexistent", "m"))
}

func TestZRankWrongType(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "SET", "str", "value")
	assertError(t, execCmd(ctx, "ZRANK", "str", "m"))
}

func TestZRange(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "ZADD", "zset", "100", "alice", "200", "bob", "150", "charlie")

	result := execCmd(ctx, "ZRANGE", "zset", "0", "-1")
	assertArrayLen(t, result, 3)
	assertBulkString(t, result.Array[0], "alice")
	assertBulkString(t, result.Array[1], "charlie")
	assertBulkString(t, result.Array[2], "bob")
}

func TestZRangeWithScores(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "ZADD", "zset", "100", "alice", "200", "bob")

	result := execCmd(ctx, "ZRANGE", "zset", "0", "-1", "WITHSCORES")
	assertArrayLen(t, result, 4)
	assertBulkString(t, result.Array[0], "alice")
	assertBulkString(t, result.Array[1], "100")
	assertBulkString(t, result.Array[2], "bob")
	assertBulkString(t, result.Array[3], "200")
}

func TestZRangeSubset(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "ZADD", "zset", "1", "a", "2", "b", "3", "c", "4", "d")

	result := execCmd(ctx, "ZRANGE", "zset", "1", "2")
	assertArrayLen(t, result, 2)
	assertBulkString(t, result.Array[0], "b")
	assertBulkString(t, result.Array[1], "c")
}

func TestZRangeNonExistent(t *testing.T) {
	ctx := newTestContext()
	result := execCmd(ctx, "ZRANGE", "nonexistent", "0", "-1")
	assertArrayLen(t, result, 0)
}

func TestZRangeInvalidIndex(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "ZADD", "zset", "1", "a")
	assertError(t, execCmd(ctx, "ZRANGE", "zset", "abc", "0"))
}

func TestZRangeWrongType(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "SET", "str", "value")
	assertError(t, execCmd(ctx, "ZRANGE", "str", "0", "-1"))
}

func TestZCard(t *testing.T) {
	ctx := newTestContext()
	assertInteger(t, execCmd(ctx, "ZCARD", "nonexistent"), 0)

	execCmd(ctx, "ZADD", "zset", "1", "a", "2", "b")
	assertInteger(t, execCmd(ctx, "ZCARD", "zset"), 2)
}

func TestZCardWrongType(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "SET", "str", "value")
	assertError(t, execCmd(ctx, "ZCARD", "str"))
}

func TestZCount(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "ZADD", "zset", "1", "a", "2", "b", "3", "c", "4", "d")

	assertInteger(t, execCmd(ctx, "ZCOUNT", "zset", "2", "3"), 2)
	assertInteger(t, execCmd(ctx, "ZCOUNT", "zset", "-inf", "+inf"), 4)
	assertInteger(t, execCmd(ctx, "ZCOUNT", "zset", "1", "1"), 1)
}

func TestZCountNonExistent(t *testing.T) {
	ctx := newTestContext()
	assertInteger(t, execCmd(ctx, "ZCOUNT", "nonexistent", "0", "100"), 0)
}

func TestZCountInvalidRange(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "ZADD", "zset", "1", "a")
	assertError(t, execCmd(ctx, "ZCOUNT", "zset", "abc", "def"))
}

func TestZCountWrongType(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "SET", "str", "value")
	assertError(t, execCmd(ctx, "ZCOUNT", "str", "0", "100"))
}

func TestUnknownCommand(t *testing.T) {
	ctx := newTestContext()
	result := execCmd(ctx, "FOOBAR")
	assertError(t, result)
}

func TestEmptyCommand(t *testing.T) {
	registry := NewRegistry()
	ctx := newTestContext()
	result := registry.Execute(ctx, []string{})
	assertError(t, result)
}

func TestCaseInsensitivity(t *testing.T) {
	ctx := newTestContext()
	execCmd(ctx, "set", "key", "value")
	assertBulkString(t, execCmd(ctx, "get", "key"), "value")
	assertBulkString(t, execCmd(ctx, "GET", "key"), "value")
}

func TestWrongArgCount(t *testing.T) {
	ctx := newTestContext()
	assertError(t, execCmd(ctx, "GET"))
	assertError(t, execCmd(ctx, "SET", "key"))
}

func TestCommand(t *testing.T) {
	ctx := newTestContext()
	result := execCmd(ctx, "COMMAND")
	assertOK(t, result)
}

func TestCommandDocs(t *testing.T) {
	ctx := newTestContext()
	result := execCmd(ctx, "COMMAND", "DOCS")
	assertArrayLen(t, result, 0)
}

func TestInfo(t *testing.T) {
	ctx := newTestContext()
	result := execCmd(ctx, "INFO")
	if result.Type != protocol.BulkString {
		t.Error("INFO should return bulk string")
	}
	if len(result.Str) == 0 {
		t.Error("INFO should return non-empty string")
	}
}

func TestInfoServer(t *testing.T) {
	ctx := newTestContext()
	result := execCmd(ctx, "INFO", "server")
	if result.Type != protocol.BulkString {
		t.Error("INFO server should return bulk string")
	}
}

func TestConfigGet(t *testing.T) {
	ctx := newTestContext()
	result := execCmd(ctx, "CONFIG", "GET", "databases")
	assertArrayLen(t, result, 2)
}

func TestConfigGetAll(t *testing.T) {
	ctx := newTestContext()
	result := execCmd(ctx, "CONFIG", "GET", "*")
	if result.Type != protocol.Array || len(result.Array) == 0 {
		t.Error("CONFIG GET * should return non-empty array")
	}
}

func TestConfigSet(t *testing.T) {
	ctx := newTestContext()
	assertOK(t, execCmd(ctx, "CONFIG", "SET", "maxmemory", "100mb"))
}

func TestConfigWrongArgs(t *testing.T) {
	ctx := newTestContext()
	assertError(t, execCmd(ctx, "CONFIG", "GET"))
}

func TestConfigUnknownSubcommand(t *testing.T) {
	ctx := newTestContext()
	assertError(t, execCmd(ctx, "CONFIG", "UNKNOWN", "param"))
}

func TestClientSetName(t *testing.T) {
	ctx := newTestContext()
	assertOK(t, execCmd(ctx, "CLIENT", "SETNAME", "myconn"))
}

func TestClientGetName(t *testing.T) {
	ctx := newTestContext()
	assertNull(t, execCmd(ctx, "CLIENT", "GETNAME"))
}

func TestClientID(t *testing.T) {
	ctx := newTestContext()
	result := execCmd(ctx, "CLIENT", "ID")
	assertInteger(t, result, 1)
}

func TestClientUnknownSubcommand(t *testing.T) {
	ctx := newTestContext()
	assertError(t, execCmd(ctx, "CLIENT", "UNKNOWN"))
}

func TestSave(t *testing.T) {
	ctx := newTestContext()
	assertOK(t, execCmd(ctx, "SAVE"))
}

func TestBgSave(t *testing.T) {
	ctx := newTestContext()
	result := execCmd(ctx, "BGSAVE")
	if result.Type != protocol.SimpleString {
		t.Error("BGSAVE should return SimpleString")
	}
}

func TestIsWriteCommand(t *testing.T) {
	writeCommands := []string{"SET", "DEL", "LPUSH", "RPUSH", "SADD", "HSET", "ZADD", "FLUSHDB"}
	for _, cmd := range writeCommands {
		if !IsWriteCommand(cmd) {
			t.Errorf("%s should be a write command", cmd)
		}
	}

	readCommands := []string{"GET", "LRANGE", "SMEMBERS", "HGET", "ZRANGE", "KEYS", "PING"}
	for _, cmd := range readCommands {
		if IsWriteCommand(cmd) {
			t.Errorf("%s should not be a write command", cmd)
		}
	}
}

func TestIsPubSubAllowed(t *testing.T) {
	allowed := []string{"SUBSCRIBE", "UNSUBSCRIBE", "PING", "QUIT"}
	for _, cmd := range allowed {
		if !IsPubSubAllowed(cmd) {
			t.Errorf("%s should be allowed in pub/sub mode", cmd)
		}
	}

	if IsPubSubAllowed("SET") {
		t.Error("SET should not be allowed in pub/sub mode")
	}
}

func TestPublish(t *testing.T) {
	ctx := newTestContext()
	assertInteger(t, execCmd(ctx, "PUBLISH", "channel", "message"), 0)
}

func TestQuit(t *testing.T) {
	ctx := newTestContext()
	assertOK(t, execCmd(ctx, "QUIT"))
}
