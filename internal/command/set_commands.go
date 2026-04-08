package command

import (
	"github.com/muhammadnabeelmehmood/redis-clone-golang/internal/protocol"
	"github.com/muhammadnabeelmehmood/redis-clone-golang/internal/storage"
)

func (r *Registry) registerSetCommands() {
	r.register("SADD", executeSAdd, 3, -1)
	r.register("SREM", executeSRem, 3, -1)
	r.register("SISMEMBER", executeSIsMember, 3, 3)
	r.register("SMEMBERS", executeSMembers, 2, 2)
	r.register("SCARD", executeSCard, 2, 2)
	r.register("SUNION", executeSUnion, 2, -1)
	r.register("SINTER", executeSInter, 2, -1)
	r.register("SDIFF", executeSDiff, 2, -1)
}

func getOrCreateSet(ctx *Context, key string) (*storage.Entry, *protocol.RESPValue) {
	entry := ctx.Store.Get(key)
	if entry == nil {
		entry = storage.NewSetEntry()
		ctx.Store.Set(key, entry)
		return entry, nil
	}

	if entry.DataType != storage.TypeSet {
		return nil, protocol.ErrWrongType
	}
	return entry, nil
}

func getSetMembers(ctx *Context, key string) (map[string]struct{}, *protocol.RESPValue) {
	entry := ctx.Store.Get(key)
	if entry == nil {
		return make(map[string]struct{}), nil
	}
	if entry.DataType != storage.TypeSet {
		return nil, protocol.ErrWrongType
	}
	return entry.AsSet(), nil
}

func executeSAdd(ctx *Context, args []string) *protocol.RESPValue {
	entry, errResp := getOrCreateSet(ctx, args[1])
	if errResp != nil {
		return errResp
	}

	set := entry.AsSet()
	var addedCount int64
	for _, member := range args[2:] {
		if _, exists := set[member]; !exists {
			set[member] = struct{}{}
			addedCount++
		}
	}

	return protocol.NewInteger(addedCount)
}

func executeSRem(ctx *Context, args []string) *protocol.RESPValue {
	entry := ctx.Store.Get(args[1])
	if entry == nil {
		return protocol.NewInteger(0)
	}

	if entry.DataType != storage.TypeSet {
		return protocol.ErrWrongType
	}

	set := entry.AsSet()
	var removedCount int64
	for _, member := range args[2:] {
		if _, exists := set[member]; exists {
			delete(set, member)
			removedCount++
		}
	}

	if len(set) == 0 {
		ctx.Store.Delete(args[1])
	}

	return protocol.NewInteger(removedCount)
}

func executeSIsMember(ctx *Context, args []string) *protocol.RESPValue {
	entry := ctx.Store.Get(args[1])
	if entry == nil {
		return protocol.NewInteger(0)
	}

	if entry.DataType != storage.TypeSet {
		return protocol.ErrWrongType
	}

	if _, exists := entry.AsSet()[args[2]]; exists {
		return protocol.NewInteger(1)
	}
	return protocol.NewInteger(0)
}

func executeSMembers(ctx *Context, args []string) *protocol.RESPValue {
	entry := ctx.Store.Get(args[1])
	if entry == nil {
		return protocol.NewArray([]*protocol.RESPValue{})
	}

	if entry.DataType != storage.TypeSet {
		return protocol.ErrWrongType
	}

	set := entry.AsSet()
	elements := make([]*protocol.RESPValue, 0, len(set))
	for member := range set {
		elements = append(elements, protocol.NewBulkString(member))
	}

	return protocol.NewArray(elements)
}

func executeSCard(ctx *Context, args []string) *protocol.RESPValue {
	entry := ctx.Store.Get(args[1])
	if entry == nil {
		return protocol.NewInteger(0)
	}

	if entry.DataType != storage.TypeSet {
		return protocol.ErrWrongType
	}

	return protocol.NewInteger(int64(len(entry.AsSet())))
}

func executeSUnion(ctx *Context, args []string) *protocol.RESPValue {
	unionResult := make(map[string]struct{})

	for _, key := range args[1:] {
		members, errResp := getSetMembers(ctx, key)
		if errResp != nil {
			return errResp
		}
		for member := range members {
			unionResult[member] = struct{}{}
		}
	}

	elements := make([]*protocol.RESPValue, 0, len(unionResult))
	for member := range unionResult {
		elements = append(elements, protocol.NewBulkString(member))
	}

	return protocol.NewArray(elements)
}

func executeSInter(ctx *Context, args []string) *protocol.RESPValue {
	if len(args) < 2 {
		return protocol.NewArray([]*protocol.RESPValue{})
	}

	firstSet, errResp := getSetMembers(ctx, args[1])
	if errResp != nil {
		return errResp
	}

	intersectionResult := copySet(firstSet)
	for _, key := range args[2:] {
		otherSet, errResp := getSetMembers(ctx, key)
		if errResp != nil {
			return errResp
		}

		for member := range intersectionResult {
			if _, exists := otherSet[member]; !exists {
				delete(intersectionResult, member)
			}
		}
	}

	elements := make([]*protocol.RESPValue, 0, len(intersectionResult))
	for member := range intersectionResult {
		elements = append(elements, protocol.NewBulkString(member))
	}

	return protocol.NewArray(elements)
}

func executeSDiff(ctx *Context, args []string) *protocol.RESPValue {
	if len(args) < 2 {
		return protocol.NewArray([]*protocol.RESPValue{})
	}

	firstSet, errResp := getSetMembers(ctx, args[1])
	if errResp != nil {
		return errResp
	}

	diffResult := copySet(firstSet)
	for _, key := range args[2:] {
		otherSet, errResp := getSetMembers(ctx, key)
		if errResp != nil {
			return errResp
		}

		for member := range otherSet {
			delete(diffResult, member)
		}
	}

	elements := make([]*protocol.RESPValue, 0, len(diffResult))
	for member := range diffResult {
		elements = append(elements, protocol.NewBulkString(member))
	}

	return protocol.NewArray(elements)
}

func copySet(original map[string]struct{}) map[string]struct{} {
	copied := make(map[string]struct{}, len(original))
	for key := range original {
		copied[key] = struct{}{}
	}
	return copied
}
