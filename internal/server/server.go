package server

import (
	"context"
	"fmt"
	"io"
	"log"
	"net"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/muhammadnabeelmehmood/redis-clone-golang/internal/command"
	"github.com/muhammadnabeelmehmood/redis-clone-golang/internal/config"
	"github.com/muhammadnabeelmehmood/redis-clone-golang/internal/persistence"
	"github.com/muhammadnabeelmehmood/redis-clone-golang/internal/protocol"
	"github.com/muhammadnabeelmehmood/redis-clone-golang/internal/pubsub"
	"github.com/muhammadnabeelmehmood/redis-clone-golang/internal/storage"
)

type Server struct {
	config        *config.Config
	listener      net.Listener
	store         storage.Engine
	registry      *command.Registry
	pubSubBroker  *pubsub.Broker
	aof           *persistence.AOF
	expiryManager *storage.ExpirationManager

	activeClients sync.WaitGroup
	clientCounter atomic.Int64
	shutdownCtx   context.Context
	shutdownFn    context.CancelFunc
}

func New(cfg *config.Config) (*Server, error) {
	memStore := storage.NewMemoryStore()

	aof, err := persistence.NewAOF(cfg.AOFFilePath, cfg.AOFEnabled)
	if err != nil {
		return nil, fmt.Errorf("initializing AOF: %w", err)
	}

	expiryManager := storage.NewExpirationManager(memStore, 100*time.Millisecond)

	ctx, cancel := context.WithCancel(context.Background())

	server := &Server{
		config:        cfg,
		store:         memStore,
		registry:      command.NewRegistry(),
		pubSubBroker:  pubsub.NewBroker(),
		aof:           aof,
		expiryManager: expiryManager,
		shutdownCtx:   ctx,
		shutdownFn:    cancel,
	}

	return server, nil
}

func (s *Server) Start() error {
	if err := s.replayAOF(); err != nil {
		log.Printf("[server] warning: AOF replay failed: %v", err)
	}

	s.expiryManager.Start()

	address := fmt.Sprintf("%s:%d", s.config.Host, s.config.Port)
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return fmt.Errorf("binding to %s: %w", address, err)
	}
	s.listener = listener

	log.Printf("[server] redis-clone-golang listening on %s", address)
	log.Printf("[server] ready to accept connections")

	for {
		conn, err := listener.Accept()
		if err != nil {
			select {
			case <-s.shutdownCtx.Done():
				return nil
			default:
				log.Printf("[server] accept error: %v", err)
				continue
			}
		}

		s.activeClients.Add(1)
		clientID := fmt.Sprintf("client-%d", s.clientCounter.Add(1))

		go s.handleConnection(conn, clientID)
	}
}

func (s *Server) Stop() {
	log.Println("[server] initiating graceful shutdown...")

	s.shutdownFn()

	if s.listener != nil {
		s.listener.Close()
	}

	s.activeClients.Wait()

	s.expiryManager.Stop()

	if err := s.aof.Close(); err != nil {
		log.Printf("[server] error closing AOF: %v", err)
	}

	log.Println("[server] shutdown complete")
}

func (s *Server) handleConnection(conn net.Conn, clientID string) {
	defer func() {
		conn.Close()
		s.activeClients.Done()
		log.Printf("[server] %s disconnected", clientID)
	}()

	log.Printf("[server] %s connected from %s", clientID, conn.RemoteAddr())

	reader := protocol.NewReader(conn)
	writer := protocol.NewWriter(conn)

	cmdCtx := &command.Context{
		Store:    s.store,
		PubSub:   s.pubSubBroker,
		AOF:      s.aof,
		Writer:   writer,
		ClientID: clientID,
	}

	for {
		select {
		case <-s.shutdownCtx.Done():
			return
		default:
		}

		conn.SetReadDeadline(time.Now().Add(s.config.IdleTimeout))

		value, err := reader.ReadCommand()
		if err != nil {
			if err == io.EOF || isConnectionClosed(err) {
				return
			}
			if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
				log.Printf("[server] %s idle timeout, disconnecting", clientID)
				return
			}
			log.Printf("[server] %s read error: %v", clientID, err)
			return
		}

		args := value.ToStringSlice()
		if len(args) == 0 {
			continue
		}

		if cmdCtx.Subscriber != nil && !command.IsPubSubAllowed(args[0]) {
			errResp := protocol.NewErrorf(
				"ERR Can't execute '%s': only (P)SUBSCRIBE / (P)UNSUBSCRIBE / PING / QUIT are allowed in this context",
				args[0],
			)
			writer.WriteValue(errResp)
			writer.Flush()
			continue
		}

		if strings.ToUpper(args[0]) == "QUIT" {
			writer.WriteValue(protocol.OK)
			writer.Flush()
			return
		}

		result := s.registry.Execute(cmdCtx, args)

		if result != nil && command.IsWriteCommand(args[0]) {
			s.aof.LogCommand(args)
		}

		if result != nil {
			writer.WriteValue(result)
			writer.Flush()
		}

		if cmdCtx.Subscriber != nil {
			s.deliverPubSubMessages(conn, cmdCtx)
			return
		}
	}
}

func (s *Server) deliverPubSubMessages(conn net.Conn, cmdCtx *command.Context) {
	reader := protocol.NewReader(conn)
	writer := cmdCtx.Writer
	subscriber := cmdCtx.Subscriber

	defer func() {
		s.pubSubBroker.UnsubscribeAll(subscriber.ID)
		close(subscriber.Messages)
	}()

	commandChannel := make(chan []string)
	errorChannel := make(chan error, 1)

	go func() {
		for {
			value, err := reader.ReadCommand()
			if err != nil {
				errorChannel <- err
				return
			}
			args := value.ToStringSlice()
			if len(args) > 0 {
				commandChannel <- args
			}
		}
	}()

	for {
		select {
		case <-s.shutdownCtx.Done():
			return

		case msg, ok := <-subscriber.Messages:
			if !ok {
				return
			}
			writer.WriteValue(msg)
			writer.Flush()

		case args := <-commandChannel:
			if strings.ToUpper(args[0]) == "QUIT" {
				writer.WriteValue(protocol.OK)
				writer.Flush()
				return
			}

			if !command.IsPubSubAllowed(args[0]) {
				errResp := protocol.NewErrorf(
					"ERR Can't execute '%s': only (P)SUBSCRIBE / (P)UNSUBSCRIBE / PING / QUIT are allowed in this context",
					args[0],
				)
				writer.WriteValue(errResp)
				writer.Flush()
				continue
			}

			result := s.registry.Execute(cmdCtx, args)
			if result != nil {
				writer.WriteValue(result)
				writer.Flush()
			}

		case err := <-errorChannel:
			if err != io.EOF {
				log.Printf("[server] %s pub/sub read error: %v", cmdCtx.ClientID, err)
			}
			return
		}
	}
}

func (s *Server) replayAOF() error {
	commands, err := s.aof.ReadAll()
	if err != nil {
		return err
	}

	if len(commands) == 0 {
		return nil
	}

	replayCtx := &command.Context{
		Store:  s.store,
		PubSub: s.pubSubBroker,
		AOF:    s.aof,
	}

	for _, args := range commands {
		s.registry.Execute(replayCtx, args)
	}

	log.Printf("[server] AOF replay restored %d commands", len(commands))
	return nil
}

func isConnectionClosed(err error) bool {
	if err == nil {
		return false
	}
	errMsg := err.Error()
	return strings.Contains(errMsg, "use of closed network connection") ||
		strings.Contains(errMsg, "connection reset by peer") ||
		strings.Contains(errMsg, "broken pipe")
}
