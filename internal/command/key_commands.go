package command

import (
	"strconv"
	"time"

	"github.com/muhammadnabeelmehmood/redis-clone-golang/internal/protocol"
)

func (r *Registry) registerKeyCommands() {
	r.register("DEL", executeDel, 2, -1)
	r.register("EXISTS", executeExists, 2, 2)
	r.register("EXPIRE", executeExpire, 3, 3)
	r.register("PEXPIRE", executePExpire, 3, 3)
	r.register("TTL", executeTTL, 2, 2)
	r.register("PTTL", executePTTL, 2, 2)
	r.register("TYPE", executeType, 2, 2)
	r.register("KEYS", executeKeys, 2, 2)
	r.register("RENAME", executeRename, 3, 3)
	r.register("PERSIST", executePersist, 2, 2)
}

func executeDel(ctx *Context, args []string) *protocol.RESPValue {
	deletedCount := ctx.Store.Delete(args[1:]...)
	return protocol.NewInteger(deletedCount)
}

func executeExists(ctx *Context, args []string) *protocol.RESPValue {
	if ctx.Store.Exists(args[1]) {
		return protocol.NewInteger(1)
	}
	return protocol.NewInteger(0)
}

func executeExpire(ctx *Context, args []string) *protocol.RESPValue {
	seconds, err := strconv.ParseInt(args[2], 10, 64)
	if err != nil {
		return protocol.ErrNotInteger
	}

	expiresAt := time.Now().Add(time.Duration(seconds) * time.Second)
	if ctx.Store.SetExpiry(args[1], expiresAt) {
		return protocol.NewInteger(1)
	}
	return protocol.NewInteger(0)
}

func executePExpire(ctx *Context, args []string) *protocol.RESPValue {
	milliseconds, err := strconv.ParseInt(args[2], 10, 64)
	if err != nil {
		return protocol.ErrNotInteger
	}

	expiresAt := time.Now().Add(time.Duration(milliseconds) * time.Millisecond)
	if ctx.Store.SetExpiry(args[1], expiresAt) {
		return protocol.NewInteger(1)
	}
	return protocol.NewInteger(0)
}

func executeTTL(ctx *Context, args []string) *protocol.RESPValue {
	return protocol.NewInteger(ctx.Store.GetTTL(args[1]))
}

func executePTTL(ctx *Context, args []string) *protocol.RESPValue {
	return protocol.NewInteger(ctx.Store.GetPTTL(args[1]))
}

func executeType(ctx *Context, args []string) *protocol.RESPValue {
	return protocol.NewSimpleString(ctx.Store.Type(args[1]))
}

func executeKeys(ctx *Context, args []string) *protocol.RESPValue {
	matchingKeys := ctx.Store.Keys(args[1])

	elements := make([]*protocol.RESPValue, 0, len(matchingKeys))
	for _, key := range matchingKeys {
		elements = append(elements, protocol.NewBulkString(key))
	}

	return protocol.NewArray(elements)
}

func executeRename(ctx *Context, args []string) *protocol.RESPValue {
	if ctx.Store.Rename(args[1], args[2]) {
		return protocol.OK
	}
	return protocol.NewError("ERR no such key")
}

func executePersist(ctx *Context, args []string) *protocol.RESPValue {
	entry := ctx.Store.Get(args[1])
	if entry == nil {
		return protocol.NewInteger(0)
	}

	if entry.ExpiresAt == nil {
		return protocol.NewInteger(0)
	}

	entry.ClearExpiry()
	return protocol.NewInteger(1)
}
