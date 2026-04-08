package command

import (
	"github.com/muhammadnabeelmehmood/redis-clone-golang/internal/protocol"
	"github.com/muhammadnabeelmehmood/redis-clone-golang/internal/storage"
)

func (r *Registry) registerHashCommands() {
	r.register("HSET", executeHSet, 4, -1)
	r.register("HGET", executeHGet, 3, 3)
	r.register("HDEL", executeHDel, 3, -1)
	r.register("HEXISTS", executeHExists, 3, 3)
	r.register("HGETALL", executeHGetAll, 2, 2)
	r.register("HLEN", executeHLen, 2, 2)
	r.register("HKEYS", executeHKeys, 2, 2)
	r.register("HVALS", executeHVals, 2, 2)
}

func getOrCreateHash(ctx *Context, key string) (*storage.Entry, *protocol.RESPValue) {
	entry := ctx.Store.Get(key)
	if entry == nil {
		entry = storage.NewHashEntry()
		ctx.Store.Set(key, entry)
		return entry, nil
	}

	if entry.DataType != storage.TypeHash {
		return nil, protocol.ErrWrongType
	}
	return entry, nil
}

func executeHSet(ctx *Context, args []string) *protocol.RESPValue {
	if (len(args)-2)%2 != 0 {
		return protocol.ErrWrongNumberOfArgs("HSET")
	}

	entry, errResp := getOrCreateHash(ctx, args[1])
	if errResp != nil {
		return errResp
	}

	hash := entry.AsHash()
	var newFieldCount int64

	for i := 2; i < len(args); i += 2 {
		field := args[i]
		value := args[i+1]

		if _, exists := hash[field]; !exists {
			newFieldCount++
		}
		hash[field] = value
	}

	return protocol.NewInteger(newFieldCount)
}

func executeHGet(ctx *Context, args []string) *protocol.RESPValue {
	entry := ctx.Store.Get(args[1])
	if entry == nil {
		return protocol.NewNullBulkString()
	}

	if entry.DataType != storage.TypeHash {
		return protocol.ErrWrongType
	}

	value, exists := entry.AsHash()[args[2]]
	if !exists {
		return protocol.NewNullBulkString()
	}

	return protocol.NewBulkString(value)
}

func executeHDel(ctx *Context, args []string) *protocol.RESPValue {
	entry := ctx.Store.Get(args[1])
	if entry == nil {
		return protocol.NewInteger(0)
	}

	if entry.DataType != storage.TypeHash {
		return protocol.ErrWrongType
	}

	hash := entry.AsHash()
	var removedCount int64

	for _, field := range args[2:] {
		if _, exists := hash[field]; exists {
			delete(hash, field)
			removedCount++
		}
	}

	if len(hash) == 0 {
		ctx.Store.Delete(args[1])
	}

	return protocol.NewInteger(removedCount)
}

func executeHExists(ctx *Context, args []string) *protocol.RESPValue {
	entry := ctx.Store.Get(args[1])
	if entry == nil {
		return protocol.NewInteger(0)
	}

	if entry.DataType != storage.TypeHash {
		return protocol.ErrWrongType
	}

	if _, exists := entry.AsHash()[args[2]]; exists {
		return protocol.NewInteger(1)
	}
	return protocol.NewInteger(0)
}

func executeHGetAll(ctx *Context, args []string) *protocol.RESPValue {
	entry := ctx.Store.Get(args[1])
	if entry == nil {
		return protocol.NewArray([]*protocol.RESPValue{})
	}

	if entry.DataType != storage.TypeHash {
		return protocol.ErrWrongType
	}

	hash := entry.AsHash()
	elements := make([]*protocol.RESPValue, 0, len(hash)*2)

	for field, value := range hash {
		elements = append(elements, protocol.NewBulkString(field))
		elements = append(elements, protocol.NewBulkString(value))
	}

	return protocol.NewArray(elements)
}

func executeHLen(ctx *Context, args []string) *protocol.RESPValue {
	entry := ctx.Store.Get(args[1])
	if entry == nil {
		return protocol.NewInteger(0)
	}

	if entry.DataType != storage.TypeHash {
		return protocol.ErrWrongType
	}

	return protocol.NewInteger(int64(len(entry.AsHash())))
}

func executeHKeys(ctx *Context, args []string) *protocol.RESPValue {
	entry := ctx.Store.Get(args[1])
	if entry == nil {
		return protocol.NewArray([]*protocol.RESPValue{})
	}

	if entry.DataType != storage.TypeHash {
		return protocol.ErrWrongType
	}

	hash := entry.AsHash()
	elements := make([]*protocol.RESPValue, 0, len(hash))
	for field := range hash {
		elements = append(elements, protocol.NewBulkString(field))
	}

	return protocol.NewArray(elements)
}

func executeHVals(ctx *Context, args []string) *protocol.RESPValue {
	entry := ctx.Store.Get(args[1])
	if entry == nil {
		return protocol.NewArray([]*protocol.RESPValue{})
	}

	if entry.DataType != storage.TypeHash {
		return protocol.ErrWrongType
	}

	hash := entry.AsHash()
	elements := make([]*protocol.RESPValue, 0, len(hash))
	for _, value := range hash {
		elements = append(elements, protocol.NewBulkString(value))
	}

	return protocol.NewArray(elements)
}
