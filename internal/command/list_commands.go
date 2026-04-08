package command

import (
	"strconv"

	"github.com/muhammadnabeelmehmood/redis-clone-golang/internal/protocol"
	"github.com/muhammadnabeelmehmood/redis-clone-golang/internal/storage"
)

func (r *Registry) registerListCommands() {
	r.register("LPUSH", executeLPush, 3, -1)
	r.register("RPUSH", executeRPush, 3, -1)
	r.register("LPOP", executeLPop, 2, 2)
	r.register("RPOP", executeRPop, 2, 2)
	r.register("LLEN", executeLLen, 2, 2)
	r.register("LRANGE", executeLRange, 4, 4)
	r.register("LINDEX", executeLIndex, 3, 3)
}

func getOrCreateList(ctx *Context, key string) (*storage.Entry, *protocol.RESPValue) {
	entry := ctx.Store.Get(key)
	if entry == nil {
		entry = storage.NewListEntry()
		ctx.Store.Set(key, entry)
		return entry, nil
	}

	if entry.DataType != storage.TypeList {
		return nil, protocol.ErrWrongType
	}
	return entry, nil
}

func executeLPush(ctx *Context, args []string) *protocol.RESPValue {
	entry, errResp := getOrCreateList(ctx, args[1])
	if errResp != nil {
		return errResp
	}

	list := entry.AsList()
	for _, element := range args[2:] {
		list = append([]string{element}, list...)
	}
	entry.Value = list

	return protocol.NewInteger(int64(len(list)))
}

func executeRPush(ctx *Context, args []string) *protocol.RESPValue {
	entry, errResp := getOrCreateList(ctx, args[1])
	if errResp != nil {
		return errResp
	}

	list := entry.AsList()
	list = append(list, args[2:]...)
	entry.Value = list

	return protocol.NewInteger(int64(len(list)))
}

func executeLPop(ctx *Context, args []string) *protocol.RESPValue {
	entry := ctx.Store.Get(args[1])
	if entry == nil {
		return protocol.NewNullBulkString()
	}

	if entry.DataType != storage.TypeList {
		return protocol.ErrWrongType
	}

	list := entry.AsList()
	if len(list) == 0 {
		return protocol.NewNullBulkString()
	}

	head := list[0]
	entry.Value = list[1:]

	if len(list) == 1 {
		ctx.Store.Delete(args[1])
	}

	return protocol.NewBulkString(head)
}

func executeRPop(ctx *Context, args []string) *protocol.RESPValue {
	entry := ctx.Store.Get(args[1])
	if entry == nil {
		return protocol.NewNullBulkString()
	}

	if entry.DataType != storage.TypeList {
		return protocol.ErrWrongType
	}

	list := entry.AsList()
	if len(list) == 0 {
		return protocol.NewNullBulkString()
	}

	tail := list[len(list)-1]
	entry.Value = list[:len(list)-1]

	if len(list) == 1 {
		ctx.Store.Delete(args[1])
	}

	return protocol.NewBulkString(tail)
}

func executeLLen(ctx *Context, args []string) *protocol.RESPValue {
	entry := ctx.Store.Get(args[1])
	if entry == nil {
		return protocol.NewInteger(0)
	}

	if entry.DataType != storage.TypeList {
		return protocol.ErrWrongType
	}

	return protocol.NewInteger(int64(len(entry.AsList())))
}

func executeLRange(ctx *Context, args []string) *protocol.RESPValue {
	entry := ctx.Store.Get(args[1])
	if entry == nil {
		return protocol.NewArray([]*protocol.RESPValue{})
	}

	if entry.DataType != storage.TypeList {
		return protocol.ErrWrongType
	}

	startIdx, err := strconv.Atoi(args[2])
	if err != nil {
		return protocol.ErrNotInteger
	}

	stopIdx, err := strconv.Atoi(args[3])
	if err != nil {
		return protocol.ErrNotInteger
	}

	list := entry.AsList()
	listLen := len(list)

	if startIdx < 0 {
		startIdx = listLen + startIdx
	}
	if stopIdx < 0 {
		stopIdx = listLen + stopIdx
	}

	if startIdx < 0 {
		startIdx = 0
	}
	if stopIdx >= listLen {
		stopIdx = listLen - 1
	}

	if startIdx > stopIdx || startIdx >= listLen {
		return protocol.NewArray([]*protocol.RESPValue{})
	}

	elements := make([]*protocol.RESPValue, 0, stopIdx-startIdx+1)
	for i := startIdx; i <= stopIdx; i++ {
		elements = append(elements, protocol.NewBulkString(list[i]))
	}

	return protocol.NewArray(elements)
}

func executeLIndex(ctx *Context, args []string) *protocol.RESPValue {
	entry := ctx.Store.Get(args[1])
	if entry == nil {
		return protocol.NewNullBulkString()
	}

	if entry.DataType != storage.TypeList {
		return protocol.ErrWrongType
	}

	index, err := strconv.Atoi(args[2])
	if err != nil {
		return protocol.ErrNotInteger
	}

	list := entry.AsList()
	listLen := len(list)

	if index < 0 {
		index = listLen + index
	}

	if index < 0 || index >= listLen {
		return protocol.NewNullBulkString()
	}

	return protocol.NewBulkString(list[index])
}
