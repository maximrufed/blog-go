package handler

import (
	"context"
	"strconv"

	blogv1 "github.com/maximrufed/blog-go/api/blog/v1"
	"github.com/maximrufed/blog-go/internal/models"
	posts "github.com/maximrufed/blog-go/internal/services"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// userIDFromContext извлекает id текущего пользователя из HTTP-заголовка,
// который grpc-gateway пробрасывает в gRPC-метаданные с префиксом "grpcgateway-".
func userIDFromContext(ctx context.Context) (int32, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return 0, status.Error(codes.Unauthenticated, "missing metadata")
	}

	values := md.Get("grpcgateway-x-user-id")
	if len(values) == 0 || values[0] == "" {
		return 0, status.Error(codes.Unauthenticated, "missing user id")
	}

	id, err := strconv.Atoi(values[0])
	if err != nil {
		return 0, status.Error(codes.InvalidArgument, "invalid user id")
	}

	return int32(id), nil
}

type BlogService struct {
	blogv1.BlogServiceServer
	posts *posts.Store
}

func New(p *posts.Store) *BlogService {
	return &BlogService{posts: p}
}

func toProtoPost(m models.Post) *blogv1.Post {
	return &blogv1.Post{
		Id:        m.ID,
		Body:      m.Body,
		CreatedAt: timestamppb.New(m.CreatedAt),
		Author: &blogv1.Author{
			Id:       m.Author.ID,
			Nickname: m.Author.Nickname,
			PhotoUrl: m.Author.PhotoUrl,
		},
		// TODO: LikesCount / LikedByMe from Redis
	}
}

func (b *BlogService) ListPosts(ctx context.Context, req *blogv1.ListPostsRequest) (*blogv1.ListPostsResponse, error) {
	items, err := b.posts.List(ctx, req.Limit, req.Offset)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "list posts: %v", err)
	}

	resp := &blogv1.ListPostsResponse{}
	for _, m := range items {
		resp.Posts = append(resp.Posts, toProtoPost(m))
	}
	return resp, nil
}

func (b *BlogService) CreatePost(ctx context.Context, req *blogv1.CreatePostRequest) (*blogv1.CreatePostResponse, error) {
	userID, err := userIDFromContext(ctx)
	if err != nil {
		return nil, err
	}

	post, err := b.posts.Create(ctx, userID, req.Body)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "create post: %v", err)
	}

	return &blogv1.CreatePostResponse{Post: toProtoPost(post)}, nil
}

func (b *BlogService) EditPost(ctx context.Context, req *blogv1.EditPostRequest) (*blogv1.EditPostResponse, error) {
	userID, err := userIDFromContext(ctx)
	if err != nil {
		return nil, err
	}

	post, err := b.posts.Update(ctx, req.Id, userID, req.Body)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "edit post: %v", err)
	}

	return &blogv1.EditPostResponse{Post: toProtoPost(post)}, nil
}

func (b *BlogService) DeletePost(ctx context.Context, req *blogv1.DeletePostRequest) (*emptypb.Empty, error) {
	userID, err := userIDFromContext(ctx)
	if err != nil {
		return nil, err
	}

	if err := b.posts.Delete(ctx, req.Id, userID); err != nil {
		return nil, status.Errorf(codes.Internal, "delete post: %v", err)
	}

	return &emptypb.Empty{}, nil
}

func (b *BlogService) LikePost(context.Context, *blogv1.LikePostRequest) (*blogv1.LikePostResponse, error) {
	return nil, status.Error(codes.Unimplemented, "LikePost not implemented")
}

func (b *BlogService) UnlikePost(context.Context, *blogv1.UnlikePostRequest) (*blogv1.UnlikePostResponse, error) {
	return nil, status.Error(codes.Unimplemented, "UnlikePost not implemented")
}
