package main

import (
	"log"

	"github.com/maximrufed/blog-go/internal/config"
	"github.com/maximrufed/blog-go/internal/handler"
	posts "github.com/maximrufed/blog-go/internal/services"
	"github.com/maximrufed/blog-go/internal/transport"
)

func main() {
	cfg := config.Get()

	postsStore, err := posts.Connect(cfg)
	if err != nil {
		log.Fatalf("posts store: %v", err)
	}

	svc := handler.New(postsStore)

	go func() {
		if err := transport.RunGrpcServer(svc, cfg); err != nil {
			log.Fatalf("grcp server %v", err)
		}
	}()

	transport.RunRestServer(svc, cfg)
}
