package command

import (
	"strings"

	"github.com/muhammadnabeelmehmood/redis-clone-golang/internal/persistence"
	"github.com/muhammadnabeelmehmood/redis-clone-golang/internal/protocol"
	"github.com/muhammadnabeelmehmood/redis-clone-golang/internal/pubsub"
	"github.com/muhammadnabeelmehmood/redis-clone-golang/internal/storage"
)

type HandlerFunc func(ctx *Context, args []string) *protocol.RESPValue

type CommandSpec struct {
	Name    string
	Handler HandlerFunc
	MinArgs int
	MaxArgs int
}

type Context struct {
	Store      storage.Engine
	PubSub     *pubsub.Broker
	AOF        *persistence.AOF
	Writer     *protocol.Writer
	ClientID   string
	Subscriber *pubsub.Subscriber
}

type Registry struct {
	commands map[string]*CommandSpec
}

func NewRegistry() *Registry {
	r := &Registry{
		commands: make(map[string]*CommandSpec),
	}

	r.registerServerCommands()
	r.registerStringCommands()
	r.registerKeyCommands()
	r.registerListCommands()
	r.registerSetCommands()
	r.registerHashCommands()
	r.registerSortedSetCommands()
	r.registerPubSubCommands()
	r.registerPersistenceCommands()

	return r
}

func (r *Registry) register(name string, handler HandlerFunc, minArgs, maxArgs int) {
	r.commands[strings.ToUpper(name)] = &CommandSpec{
		Name:    strings.ToUpper(name),
		Handler: handler,
		MinArgs: minArgs,
		MaxArgs: maxArgs,
	}
}

func (r *Registry) Execute(ctx *Context, args []string) *protocol.RESPValue {
	if len(args) == 0 {
		return protocol.NewError("ERR empty command")
	}

	commandName := strings.ToUpper(args[0])

	spec, exists := r.commands[commandName]
	if !exists {
		return protocol.ErrUnknownCommand(args[0])
	}

	argCount := len(args)
	if argCount < spec.MinArgs {
		return protocol.ErrWrongNumberOfArgs(args[0])
	}
	if spec.MaxArgs != -1 && argCount > spec.MaxArgs {
		return protocol.ErrWrongNumberOfArgs(args[0])
	}

	return spec.Handler(ctx, args)
}

func IsWriteCommand(commandName string) bool {
	writeCommands := map[string]bool{
		"SET": true, "MSET": true, "INCR": true, "DECR": true,
		"INCRBY": true, "DECRBY": true, "APPEND": true,
		"DEL": true, "EXPIRE": true, "PEXPIRE": true, "RENAME": true,
		"LPUSH": true, "RPUSH": true, "LPOP": true, "RPOP": true,
		"SADD": true, "SREM": true,
		"HSET": true, "HDEL": true,
		"ZADD": true, "ZREM": true,
		"FLUSHDB": true, "SELECT": true,
	}
	return writeCommands[strings.ToUpper(commandName)]
}
