package main

import (
	"log"

	"github.com/maximrufed/blog-go/internal/config"
	"github.com/maximrufed/blog-go/internal/handler"
	"github.com/maximrufed/blog-go/internal/logger"
	posts "github.com/maximrufed/blog-go/internal/services"
	"github.com/maximrufed/blog-go/internal/transport"
)

func main() {
	cfg := config.Get()

	if err := logger.Init(); err != nil {
		log.Fatalf("logger: %v", err)
	}
	defer logger.Log.Sync()

	postsStore, err := posts.Connect(cfg)
	if err != nil {
		log.Fatalf("posts store: %v", err)
	}

	likesStore, err := posts.ConnectRedis(cfg)
	if err != nil {
		log.Fatalf("redis store: %v", err)
	}

	svc := handler.New(postsStore, likesStore)

	go func() {
		if err := transport.RunGrpcServer(svc, cfg); err != nil {
			log.Fatalf("grcp server %v", err)
		}
	}()

	transport.RunRestServer(svc, cfg)
}
