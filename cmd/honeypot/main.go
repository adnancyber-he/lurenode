package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/example/gohoneypot/internal/api"
	"github.com/example/gohoneypot/internal/collector"
	"github.com/example/gohoneypot/internal/config"
	"github.com/example/gohoneypot/internal/services"
	"github.com/example/gohoneypot/internal/storage"
)

func main() {
	configPath := flag.String("config", "configs/config.yaml", "configuration file")
	flag.Parse()
	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatal(err)
	}
	store, err := storage.Open(cfg.LogPath)
	if err != nil {
		log.Fatal(err)
	}
	defer store.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c := collector.New(store)
	go c.Run(ctx)
	m := &services.Manager{Address: cfg.ListenAddress, Collector: c, Timeout: time.Duration(cfg.ConnectionTimeoutSeconds) * time.Second, MaxConnections: cfg.MaxConnections}
	ports := []struct {
		name string
		port int
	}{{"ssh", cfg.SSHPort}, {"http", cfg.HTTPPort}, {"ftp", cfg.FTPPort}, {"telnet", cfg.TelnetPort}, {"mysql", cfg.MySQLPort}}
	for _, s := range ports {
		if err := m.Start(ctx, s.port, s.name); err != nil {
			log.Printf("start %s: %v", s.name, err)
		} else {
			log.Printf("%s honeypot listening on %d", s.name, s.port)
		}
	}
	apiServer := &api.Server{Store: store}
	mux := http.NewServeMux()
	mux.Handle("/api/", apiServer.Handler())
	server := &http.Server{Addr: cfg.APIAddress, Handler: mux}
	go func() {
		log.Printf("API listening on %s", cfg.APIAddress)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	log.Println("shutting down")
	cancel()
	server.Shutdown(context.Background())
	_ = filepath.Clean(cfg.LogPath)
}
