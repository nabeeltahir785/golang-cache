package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/muhammadnabeelmehmood/redis-clone-golang/internal/config"
	"github.com/muhammadnabeelmehmood/redis-clone-golang/internal/server"
)

func main() {
	log.SetFlags(log.Ldate | log.Ltime | log.Lmicroseconds)

	printBanner()

	cfg := config.DefaultConfig()

	srv, err := server.New(cfg)
	if err != nil {
		log.Fatalf("[main] failed to create server: %v", err)
	}

	signalChannel := make(chan os.Signal, 1)
	signal.Notify(signalChannel, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		sig := <-signalChannel
		log.Printf("[main] received signal: %s", sig)
		srv.Stop()
		os.Exit(0)
	}()

	if err := srv.Start(); err != nil {
		log.Fatalf("[main] server error: %v", err)
	}
}

func printBanner() {
	banner := `
  ____          _ _        ____ _                  
 |  _ \ ___  __| (_)___   / ___| | ___  _ __   ___ 
 | |_) / _ \/ _' | / __| | |   | |/ _ \| '_ \ / _ \
 |  _ <  __/ (_| | \__ \ | |___| | (_) | | | |  __/
 |_| \_\___|\__,_|_|___/  \____|_|\___/|_| |_|\___|
                                                     
  Built with Go • RESP2 Compatible • redis-cli Ready
  ─────────────────────────────────────────────────── 
`
	log.Print(banner)
}
