package command

import (
	"strconv"
	"strings"
	"time"

	"github.com/muhammadnabeelmehmood/redis-clone-golang/internal/protocol"
	"github.com/muhammadnabeelmehmood/redis-clone-golang/internal/storage"
)

func (r *Registry) registerStringCommands() {
	r.register("SET", executeSet, 3, -1)
	r.register("GET", executeGet, 2, 2)
	r.register("MSET", executeMSet, 3, -1)
	r.register("MGET", executeMGet, 2, -1)
	r.register("INCR", executeIncr, 2, 2)
	r.register("DECR", executeDecr, 2, 2)
	r.register("INCRBY", executeIncrBy, 3, 3)
	r.register("DECRBY", executeDecrBy, 3, 3)
	r.register("APPEND", executeAppend, 3, 3)
	r.register("STRLEN", executeStrlen, 2, 2)
}

func executeSet(ctx *Context, args []string) *protocol.RESPValue {
	key := args[1]
	value := args[2]

	var expiresAt *time.Time
	onlyIfNotExists := false
	onlyIfExists := false

	for i := 3; i < len(args); i++ {
		option := strings.ToUpper(args[i])
		switch option {
		case "EX":
			if i+1 >= len(args) {
				return protocol.ErrSyntax
			}
			i++
			seconds, err := strconv.ParseInt(args[i], 10, 64)
			if err != nil || seconds <= 0 {
				return protocol.ErrNotInteger
			}
			t := time.Now().Add(time.Duration(seconds) * time.Second)
			expiresAt = &t

		case "PX":
			if i+1 >= len(args) {
				return protocol.ErrSyntax
			}
			i++
			milliseconds, err := strconv.ParseInt(args[i], 10, 64)
			if err != nil || milliseconds <= 0 {
				return protocol.ErrNotInteger
			}
			t := time.Now().Add(time.Duration(milliseconds) * time.Millisecond)
			expiresAt = &t

		case "NX":
			onlyIfNotExists = true

		case "XX":
			onlyIfExists = true

		default:
			return protocol.ErrSyntax
		}
	}

	keyExists := ctx.Store.Exists(key)
	if onlyIfNotExists && keyExists {
		return protocol.NewNullBulkString()
	}
	if onlyIfExists && !keyExists {
		return protocol.NewNullBulkString()
	}

	entry := storage.NewStringEntry(value)
	if expiresAt != nil {
		entry.SetExpiry(*expiresAt)
	}

	ctx.Store.Set(key, entry)
	return protocol.OK
}

func executeGet(ctx *Context, args []string) *protocol.RESPValue {
	entry := ctx.Store.Get(args[1])
	if entry == nil {
		return protocol.NewNullBulkString()
	}

	if entry.DataType != storage.TypeString {
		return protocol.ErrWrongType
	}

	return protocol.NewBulkString(entry.AsString())
}

func executeMSet(ctx *Context, args []string) *protocol.RESPValue {
	if (len(args)-1)%2 != 0 {
		return protocol.ErrWrongNumberOfArgs("MSET")
	}

	for i := 1; i < len(args); i += 2 {
		ctx.Store.Set(args[i], storage.NewStringEntry(args[i+1]))
	}

	return protocol.OK
}

func executeMGet(ctx *Context, args []string) *protocol.RESPValue {
	values := make([]*protocol.RESPValue, 0, len(args)-1)

	for _, key := range args[1:] {
		entry := ctx.Store.Get(key)
		if entry == nil || entry.DataType != storage.TypeString {
			values = append(values, protocol.NewNullBulkString())
		} else {
			values = append(values, protocol.NewBulkString(entry.AsString()))
		}
	}

	return protocol.NewArray(values)
}

func executeIncr(ctx *Context, args []string) *protocol.RESPValue {
	return incrByAmount(ctx, args[1], 1)
}

func executeDecr(ctx *Context, args []string) *protocol.RESPValue {
	return incrByAmount(ctx, args[1], -1)
}

func executeIncrBy(ctx *Context, args []string) *protocol.RESPValue {
	increment, err := strconv.ParseInt(args[2], 10, 64)
	if err != nil {
		return protocol.ErrNotInteger
	}
	return incrByAmount(ctx, args[1], increment)
}

func executeDecrBy(ctx *Context, args []string) *protocol.RESPValue {
	decrement, err := strconv.ParseInt(args[2], 10, 64)
	if err != nil {
		return protocol.ErrNotInteger
	}
	return incrByAmount(ctx, args[1], -decrement)
}

func incrByAmount(ctx *Context, key string, delta int64) *protocol.RESPValue {
	entry := ctx.Store.Get(key)

	var currentValue int64
	if entry != nil {
		if entry.DataType != storage.TypeString {
			return protocol.ErrWrongType
		}
		parsed, err := strconv.ParseInt(entry.AsString(), 10, 64)
		if err != nil {
			return protocol.ErrNotInteger
		}
		currentValue = parsed
	}

	newValue := currentValue + delta
	ctx.Store.Set(key, storage.NewStringEntry(strconv.FormatInt(newValue, 10)))

	return protocol.NewInteger(newValue)
}

func executeAppend(ctx *Context, args []string) *protocol.RESPValue {
	key := args[1]
	appendValue := args[2]

	entry := ctx.Store.Get(key)
	if entry == nil {
		ctx.Store.Set(key, storage.NewStringEntry(appendValue))
		return protocol.NewInteger(int64(len(appendValue)))
	}

	if entry.DataType != storage.TypeString {
		return protocol.ErrWrongType
	}

	newValue := entry.AsString() + appendValue
	entry.Value = newValue
	return protocol.NewInteger(int64(len(newValue)))
}

func executeStrlen(ctx *Context, args []string) *protocol.RESPValue {
	entry := ctx.Store.Get(args[1])
	if entry == nil {
		return protocol.NewInteger(0)
	}

	if entry.DataType != storage.TypeString {
		return protocol.ErrWrongType
	}

	return protocol.NewInteger(int64(len(entry.AsString())))
}
