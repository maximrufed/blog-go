package transport

import (
	"log"
	"net"

	blogv1 "github.com/maximrufed/blog-go/api/blog/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func RunGrpcServer(addr string, svc blogv1.BlogServiceServer) error {
	s := grpc.NewServer()
	blogv1.RegisterBlogServiceServer(s, svc)
	reflection.Register(s)

	lis, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	log.Printf("grpc server listening on %s", addr)

	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
	return nil
}
