package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"time"

	"github.com/nats-io/nats.go"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	searchpb "yadro.com/course/proto/search"
	"yadro.com/course/search/adapters/db"
	searchgrpc "yadro.com/course/search/adapters/grpc"
	"yadro.com/course/search/adapters/words"
	"yadro.com/course/search/config"
	"yadro.com/course/search/core"
)

func main() {

	// config
	var configPath string
	flag.StringVar(&configPath, "config", "config.yaml", "server configuration file")
	flag.Parse()
	cfg := config.MustLoad(configPath)

	// logger
	log := mustMakeLogger(cfg.LogLevel)

	if err := run(cfg, log); err != nil {
		log.Error("server failed", "error", err)
		os.Exit(1)
	}
}

func run(cfg config.Config, log *slog.Logger) error {
	log.Info("starting server")
	log.Debug("debug messages are enabled")

	// context for Ctrl-C
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	// words adapter
	words, err := words.NewClient(cfg.WordsAddress, log)
	if err != nil {
		return fmt.Errorf("failed create Words client: %v", err)
	}

	// database adapter
	storage, err := db.New(log, cfg.DBAddress)
	if err != nil {
		return fmt.Errorf("failed to connect to db: %v", err)
	}

	// service
	searcher, err := core.NewService(log, storage, words, cfg.MaxPhraseSize)
	if err != nil {
		return fmt.Errorf("failed create Search service: %v", err)
	}

	// index
	nc, err := nats.Connect(cfg.NATSAddress)
	if err != nil {
		return err
	}
	defer nc.Close()

	go func() {
		log.Info("starting index orchestrator")

		for {
			if err := searcher.BuildIndex(ctx); err != nil {
				log.Error("failed to build initial index, retrying...", "error", err)

				select {
				case <-time.After(2 * time.Second):
					continue
				case <-ctx.Done():
					log.Info("index orchestrator stopped during bootstrap")
					return
				}
			}

			log.Info("initial index build completed")
			break
		}

		sub, err := nc.Subscribe("xkcd.db.updated", func(msg *nats.Msg) {
			log.Info("db update event received")

			if err := searcher.BuildIndex(ctx); err != nil {
				log.Error("failed to rebuild index from event", "error", err)
			} else {
				log.Info("index rebuilt from event")
			}
		})

		if err != nil {
			log.Error("failed to subscribe to nats", "error", err)
			return
		}

		ticker := time.NewTicker(cfg.IndexTTL)
		defer ticker.Stop()

		go func() {
			<-ctx.Done()
			log.Info("stopping index orchestrator")
			if err := sub.Unsubscribe(); err != nil {
				log.Error("failed to unsubscribe from nats", "error", err)
			}
		}()

		for {
			select {
			case <-ticker.C:
				log.Info("scheduled full index rebuild (24h)")

				if err := searcher.BuildIndex(ctx); err != nil {
					log.Error("failed scheduled rebuild", "error", err)
				}

			case <-ctx.Done():
				return
			}
		}
	}()

	// grpc server
	listener, err := net.Listen("tcp", cfg.Address)
	if err != nil {
		return fmt.Errorf("failed to listen: %v", err)
	}

	s := grpc.NewServer()
	searchpb.RegisterSearchServer(s, searchgrpc.NewServer(searcher))
	reflection.Register(s)

	go func() {
		<-ctx.Done()
		log.Debug("shutting down server")
		s.GracefulStop()
	}()

	if err := s.Serve(listener); err != nil {
		return fmt.Errorf("failed to serve: %v", err)
	}
	return nil
}

func mustMakeLogger(logLevel string) *slog.Logger {
	var level slog.Level
	switch logLevel {
	case "DEBUG":
		level = slog.LevelDebug
	case "INFO":
		level = slog.LevelInfo
	case "ERROR":
		level = slog.LevelError
	default:
		panic("unknown log level: " + logLevel)
	}
	handler := slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level})
	return slog.New(handler)
}
