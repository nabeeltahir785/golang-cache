package command

import (
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/muhammadnabeelmehmood/redis-clone-golang/internal/protocol"
)

var serverStartTime = time.Now()

func (r *Registry) registerServerCommands() {
	r.register("PING", executePing, 1, 2)
	r.register("ECHO", executeEcho, 2, 2)
	r.register("QUIT", executeQuit, 1, 1)
	r.register("SELECT", executeSelect, 2, 2)
	r.register("DBSIZE", executeDBSize, 1, 1)
	r.register("FLUSHDB", executeFlushDB, 1, 1)
	r.register("COMMAND", executeCommand, 1, -1)
	r.register("INFO", executeInfo, 1, 2)
	r.register("CONFIG", executeConfig, 2, -1)
	r.register("CLIENT", executeClient, 2, -1)
}

func executePing(ctx *Context, args []string) *protocol.RESPValue {
	if len(args) == 2 {
		return protocol.NewBulkString(args[1])
	}
	return protocol.PONG
}

func executeEcho(ctx *Context, args []string) *protocol.RESPValue {
	return protocol.NewBulkString(args[1])
}

func executeQuit(ctx *Context, args []string) *protocol.RESPValue {
	return protocol.OK
}

func executeSelect(ctx *Context, args []string) *protocol.RESPValue {
	dbIndex, err := strconv.Atoi(args[1])
	if err != nil {
		return protocol.ErrNotInteger
	}

	if !ctx.Store.SelectDB(dbIndex) {
		return protocol.NewError("ERR DB index is out of range")
	}

	return protocol.OK
}

func executeDBSize(ctx *Context, args []string) *protocol.RESPValue {
	return protocol.NewInteger(ctx.Store.DBSize())
}

func executeFlushDB(ctx *Context, args []string) *protocol.RESPValue {
	ctx.Store.FlushDB()
	return protocol.OK
}

func executeCommand(ctx *Context, args []string) *protocol.RESPValue {
	if len(args) >= 2 && strings.ToUpper(args[1]) == "DOCS" {
		return protocol.NewArray([]*protocol.RESPValue{})
	}
	return protocol.OK
}

func executeInfo(ctx *Context, args []string) *protocol.RESPValue {
	section := "all"
	if len(args) >= 2 {
		section = strings.ToLower(args[1])
	}

	var builder strings.Builder

	if section == "all" || section == "server" {
		writeServerInfo(&builder)
	}
	if section == "all" || section == "memory" {
		writeMemoryInfo(&builder)
	}
	if section == "all" || section == "clients" {
		writeClientsInfo(&builder)
	}
	if section == "all" || section == "keyspace" {
		writeKeyspaceInfo(&builder, ctx)
	}

	return protocol.NewBulkString(builder.String())
}

func writeServerInfo(b *strings.Builder) {
	b.WriteString("# Server\r\n")
	b.WriteString("redis_version:7.0.0-goredis\r\n")
	b.WriteString(fmt.Sprintf("go_version:%s\r\n", runtime.Version()))
	b.WriteString(fmt.Sprintf("process_id:%d\r\n", os.Getpid()))
	b.WriteString(fmt.Sprintf("uptime_in_seconds:%d\r\n", int64(time.Since(serverStartTime).Seconds())))
	b.WriteString(fmt.Sprintf("uptime_in_days:%d\r\n", int64(time.Since(serverStartTime).Hours()/24)))
	b.WriteString(fmt.Sprintf("os:%s %s\r\n", runtime.GOOS, runtime.GOARCH))
	b.WriteString("\r\n")
}

func writeMemoryInfo(b *strings.Builder) {
	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)

	b.WriteString("# Memory\r\n")
	b.WriteString(fmt.Sprintf("used_memory:%d\r\n", memStats.Alloc))
	b.WriteString(fmt.Sprintf("used_memory_human:%s\r\n", formatBytes(memStats.Alloc)))
	b.WriteString(fmt.Sprintf("used_memory_peak:%d\r\n", memStats.TotalAlloc))
	b.WriteString(fmt.Sprintf("total_system_memory:%d\r\n", memStats.Sys))
	b.WriteString(fmt.Sprintf("num_goroutines:%d\r\n", runtime.NumGoroutine()))
	b.WriteString("\r\n")
}

func writeClientsInfo(b *strings.Builder) {
	b.WriteString("# Clients\r\n")
	b.WriteString(fmt.Sprintf("connected_clients:%d\r\n", runtime.NumGoroutine()-2))
	b.WriteString("\r\n")
}

func writeKeyspaceInfo(b *strings.Builder, ctx *Context) {
	b.WriteString("# Keyspace\r\n")
	keyCount := ctx.Store.KeyCount()
	if keyCount > 0 {
		b.WriteString(fmt.Sprintf("db%d:keys=%d,expires=0\r\n", ctx.Store.CurrentDB(), keyCount))
	}
	b.WriteString("\r\n")
}

func formatBytes(bytes uint64) string {
	const (
		kb = 1024
		mb = kb * 1024
		gb = mb * 1024
	)

	switch {
	case bytes >= gb:
		return fmt.Sprintf("%.2fG", float64(bytes)/float64(gb))
	case bytes >= mb:
		return fmt.Sprintf("%.2fM", float64(bytes)/float64(mb))
	case bytes >= kb:
		return fmt.Sprintf("%.2fK", float64(bytes)/float64(kb))
	default:
		return fmt.Sprintf("%dB", bytes)
	}
}

func executeConfig(ctx *Context, args []string) *protocol.RESPValue {
	if len(args) < 3 {
		return protocol.ErrWrongNumberOfArgs("CONFIG")
	}

	subcommand := strings.ToUpper(args[1])

	switch subcommand {
	case "GET":
		return executeConfigGet(args[2])
	case "SET":
		if len(args) < 4 {
			return protocol.ErrWrongNumberOfArgs("CONFIG SET")
		}
		return executeConfigSet(args[2], args[3])
	default:
		return protocol.NewErrorf("ERR unknown subcommand '%s'", args[1])
	}
}

func executeConfigGet(parameter string) *protocol.RESPValue {
	configValues := map[string]string{
		"save":             "",
		"appendonly":       "no",
		"maxmemory":        "0",
		"maxmemory-policy": "noeviction",
		"databases":        "16",
		"hz":               "10",
		"bind":             "0.0.0.0",
	}

	elements := make([]*protocol.RESPValue, 0)

	if parameter == "*" {
		for key, value := range configValues {
			elements = append(elements, protocol.NewBulkString(key))
			elements = append(elements, protocol.NewBulkString(value))
		}
	} else if value, exists := configValues[strings.ToLower(parameter)]; exists {
		elements = append(elements, protocol.NewBulkString(parameter))
		elements = append(elements, protocol.NewBulkString(value))
	}

	return protocol.NewArray(elements)
}

func executeConfigSet(parameter, value string) *protocol.RESPValue {
	return protocol.OK
}

func executeClient(ctx *Context, args []string) *protocol.RESPValue {
	subcommand := strings.ToUpper(args[1])

	switch subcommand {
	case "SETNAME":
		if len(args) < 3 {
			return protocol.ErrWrongNumberOfArgs("CLIENT SETNAME")
		}
		return protocol.OK
	case "GETNAME":
		return protocol.NewNullBulkString()
	case "ID":
		return protocol.NewInteger(1)
	case "INFO":
		return protocol.NewBulkString(fmt.Sprintf("id=%s\r\n", ctx.ClientID))
	default:
		return protocol.NewErrorf("ERR unknown subcommand '%s'", args[1])
	}
}
