package main

import (
	"log"

	"github.com/maximrufed/blog-go/internal/server"
	"github.com/maximrufed/blog-go/internal/transport"
)

func main() {
	svc := &server.BlogService{}

	go func() {
		if err := transport.RunGrpcServer(":50051", svc); err != nil {
			log.Fatalf("grcp server %v")
		}
	}()

	transport.RunRestServer(svc)
}
