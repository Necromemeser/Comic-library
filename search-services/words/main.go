package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"yadro.com/course/words/words"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/reflection"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"

	"github.com/ilyakaznacheev/cleanenv"

	wordspb "yadro.com/course/proto/words"
)

const maxPhraseLen = 20000

type server struct {
	wordspb.UnimplementedWordsServer
}

type Config struct {
	Port          string `yaml:"port" env:"WORDS_ADDRESS" env-default:"8081"`
	MaxPhraseSize int    `yaml:"maxPhraseSize" env-default:"4099"`
}

func (s *server) Ping(_ context.Context, in *emptypb.Empty) (*emptypb.Empty, error) {
	return nil, nil
}

func (s *server) Norm(ctx context.Context, in *wordspb.WordsRequest) (*wordspb.WordsReply, error) {
	if len(in.Phrase) > maxPhraseLen {
		return nil, status.Error(
			codes.ResourceExhausted,
			"phrase is larger than +"+strconv.Itoa(maxPhraseLen),
		)
	}
	words, err := words.NormalizedPhrase(ctx, in.Phrase)
	if err != nil {
		return nil, err
	}
	return &wordspb.WordsReply{Words: words}, nil
}

func main() {

	var cfg Config
	var configPath string

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	flag.StringVar(&configPath, "config", "config.yaml", "path to config file")
	flag.Parse()

	err := cleanenv.ReadConfig(configPath, &cfg)
	if err != nil {
		logger.Error(fmt.Sprintf("config file error: %v", err))
		os.Exit(1)
	}

	listener, err := net.Listen("tcp", cfg.Port)
	if err != nil {
		logger.Error(fmt.Sprintf("failed to listen: %v", err))
		os.Exit(1)
	}

	s := grpc.NewServer(
		grpc.MaxRecvMsgSize(cfg.MaxPhraseSize),
	)
	wordspb.RegisterWordsServer(s, &server{})
	reflection.Register(s)

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	go func() {
		logger.Info("starting gRPC server", "port", cfg.Port)

		if err := s.Serve(listener); err != nil {
			logger.Error(fmt.Sprintf("failed to serve: %v", err))
		}
	}()

	<-stop
	logger.Info("shutting down server...")

	s.GracefulStop()

	logger.Info("server stopped")
}
