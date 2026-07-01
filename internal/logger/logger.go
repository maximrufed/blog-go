package logger

import (
	"context"
	"encoding/json"
	"time"

	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

var Log *zap.Logger

func Init() error {
	logger, err := zap.NewProduction()
	if err != nil {
		return err
	}
	Log = logger
	return nil
}

func protoToJson(v any) json.RawMessage {
	m, ok := v.(proto.Message)
	if !ok {
		return json.RawMessage(`null`)
	}
	b, err := protojson.Marshal(m)
	if err != nil {
		return json.RawMessage(`null`)
	}
	return json.RawMessage(b)
}

func LoggingUnaryInterceptor(log *zap.Logger) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		start := time.Now()
		log.Sync()

		resp, err := handler(ctx, req)

		st, _ := status.FromError(err)

		log.Info("grpc request",
			zap.String("method", info.FullMethod),
			zap.String("code", st.Code().String()),
			zap.Duration("duration", time.Since(start)),
			zap.Any("request", protoToJson(req)),
			zap.Any("response", protoToJson(resp)),
		)

		return resp, err
	}
}
