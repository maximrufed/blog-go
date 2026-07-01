package transport

import (
	"log"
	"net"

	blogv1 "github.com/maximrufed/blog-go/api/blog/v1"
	"github.com/maximrufed/blog-go/internal/config"
	"github.com/maximrufed/blog-go/internal/logger"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func RunGrpcServer(svc blogv1.BlogServiceServer, cfg *config.Config) error {
	s := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			// grpc_zap.UnaryServerInterceptor(logger.Log),
			logger.LoggingUnaryInterceptor(logger.Log),
		),
	)
	blogv1.RegisterBlogServiceServer(s, svc)
	reflection.Register(s)

	lis, err := net.Listen("tcp", cfg.GRCPAddr)
	if err != nil {
		return err
	}
	log.Printf("grpc server listening on %s", cfg.GRCPAddr)

	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
	return nil
}
