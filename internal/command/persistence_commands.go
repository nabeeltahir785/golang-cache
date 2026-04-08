package command

import (
	"log"

	"github.com/muhammadnabeelmehmood/redis-clone-golang/internal/protocol"
)

func (r *Registry) registerPersistenceCommands() {
	r.register("SAVE", executeSave, 1, 1)
	r.register("BGSAVE", executeBgSave, 1, 1)
}

func executeSave(ctx *Context, args []string) *protocol.RESPValue {
	if ctx.AOF == nil || !ctx.AOF.IsEnabled() {
		return protocol.OK
	}

	if err := ctx.AOF.Sync(); err != nil {
		log.Printf("[persistence] SAVE failed: %v", err)
		return protocol.NewError("ERR save failed")
	}

	log.Println("[persistence] SAVE completed successfully")
	return protocol.OK
}

func executeBgSave(ctx *Context, args []string) *protocol.RESPValue {
	if ctx.AOF == nil || !ctx.AOF.IsEnabled() {
		return protocol.NewSimpleString("Background saving started")
	}

	go func() {
		if err := ctx.AOF.Sync(); err != nil {
			log.Printf("[persistence] BGSAVE failed: %v", err)
			return
		}
		log.Println("[persistence] BGSAVE completed successfully")
	}()

	return protocol.NewSimpleString("Background saving started")
}
