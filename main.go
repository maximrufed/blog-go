package main

import (
	"log"

	"github.com/maximrufed/blog-go/internal/config"
	"github.com/maximrufed/blog-go/internal/server"
	"github.com/maximrufed/blog-go/internal/transport"
)

func main() {
	cfg := config.Get()
	svc := &server.BlogService{}

	go func() {
		if err := transport.RunGrpcServer(svc, cfg); err != nil {
			log.Fatalf("grcp server %v", err)
		}
	}()

	transport.RunRestServer(svc, cfg)
}
