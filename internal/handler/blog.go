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

const homePageLimit = 10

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
	likes *posts.Likes
}

func New(p *posts.Store, l *posts.Likes) *BlogService {
	return &BlogService{posts: p, likes: l}
}

func toProtoPost(m models.Post, likesCount int64, likedByMe bool) *blogv1.Post {
	return &blogv1.Post{
		Id:        m.ID,
		Body:      m.Body,
		CreatedAt: timestamppb.New(m.CreatedAt),
		Author: &blogv1.Author{
			Id:       m.Author.ID,
			Nickname: m.Author.Nickname,
			PhotoUrl: m.Author.PhotoUrl,
		},
		LikesCount: int32(likesCount),
		LikedByMe:  likedByMe,
	}
}

func cachedToProtoPost(c posts.CachedPost, likedByMe bool) *blogv1.Post {
	return &blogv1.Post{
		Id:        c.ID,
		Body:      c.Body,
		CreatedAt: timestamppb.New(c.CreatedAt),
		Author: &blogv1.Author{
			Id:       c.AuthorID,
			Nickname: c.Nickname,
			PhotoUrl: c.PhotoUrl,
		},
		LikesCount: int32(c.LikesCount),
		LikedByMe:  likedByMe,
	}
}

func toCachedPost(m models.Post, likesCount int64) posts.CachedPost {
	return posts.CachedPost{
		ID:         m.ID,
		Body:       m.Body,
		CreatedAt:  m.CreatedAt,
		AuthorID:   m.Author.ID,
		Nickname:   m.Author.Nickname,
		PhotoUrl:   m.Author.PhotoUrl,
		LikesCount: likesCount,
	}
}

func (b *BlogService) ListPosts(ctx context.Context, req *blogv1.ListPostsRequest) (*blogv1.ListPostsResponse, error) {
	// Авторизация не обязательна
	userID, _ := userIDFromContext(ctx)

	if req.Offset == 0 && req.Limit == homePageLimit {
		return b.listHome(ctx, userID)
	}

	items, err := b.posts.List(ctx, req.Limit, req.Offset)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "list posts: %v", err)
	}

	ids := postIDs(items)
	counts, liked, err := b.likes.Stats(ctx, ids, userID)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "likes stats: %v", err)
	}

	resp := &blogv1.ListPostsResponse{}
	for _, m := range items {
		resp.Posts = append(resp.Posts, toProtoPost(m, counts[m.ID], liked[m.ID]))
	}
	return resp, nil
}

func (b *BlogService) listHome(ctx context.Context, userID int32) (*blogv1.ListPostsResponse, error) {
	cached, hit, err := b.likes.GetHome(ctx)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "cache get: %v", err)
	}

	if !hit {
		items, err := b.posts.List(ctx, homePageLimit, 0)
		if err != nil {
			return nil, status.Errorf(codes.Internal, "list posts: %v", err)
		}

		counts, _, err := b.likes.Stats(ctx, postIDs(items), 0)
		if err != nil {
			return nil, status.Errorf(codes.Internal, "likes stats: %v", err)
		}

		cached = make([]posts.CachedPost, 0, len(items))
		for _, m := range items {
			cached = append(cached, toCachedPost(m, counts[m.ID]))
		}

		if err := b.likes.SetHome(ctx, cached); err != nil {
			return nil, status.Errorf(codes.Internal, "cache set: %v", err)
		}
	}

	ids := make([]int32, 0, len(cached))
	for _, c := range cached {
		ids = append(ids, c.ID)
	}

	liked, err := b.likes.LikedFlags(ctx, ids, userID)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "liked flags: %v", err)
	}

	resp := &blogv1.ListPostsResponse{}
	for _, c := range cached {
		resp.Posts = append(resp.Posts, cachedToProtoPost(c, liked[c.ID]))
	}
	return resp, nil
}

func postIDs(items []models.Post) []int32 {
	ids := make([]int32, 0, len(items))
	for _, m := range items {
		ids = append(ids, m.ID)
	}
	return ids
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

	return &blogv1.CreatePostResponse{Post: toProtoPost(post, 0, false)}, nil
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

	count, err := b.likes.Count(ctx, post.ID)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "likes count: %v", err)
	}
	likedByMe, err := b.likes.LikedByMe(ctx, post.ID, userID)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "liked by me: %v", err)
	}

	return &blogv1.EditPostResponse{Post: toProtoPost(post, count, likedByMe)}, nil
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

func (b *BlogService) LikePost(ctx context.Context, req *blogv1.LikePostRequest) (*blogv1.LikePostResponse, error) {
	userID, err := userIDFromContext(ctx)
	if err != nil {
		return nil, err
	}

	if err := b.likes.Like(ctx, req.Id, userID); err != nil {
		return nil, status.Errorf(codes.Internal, "like post: %v", err)
	}

	post, err := b.refreshedPost(ctx, req.Id, userID)
	if err != nil {
		return nil, err
	}
	return &blogv1.LikePostResponse{Post: post}, nil
}

func (b *BlogService) UnlikePost(ctx context.Context, req *blogv1.UnlikePostRequest) (*blogv1.UnlikePostResponse, error) {
	userID, err := userIDFromContext(ctx)
	if err != nil {
		return nil, err
	}

	if err := b.likes.Unlike(ctx, req.Id, userID); err != nil {
		return nil, status.Errorf(codes.Internal, "unlike post: %v", err)
	}

	post, err := b.refreshedPost(ctx, req.Id, userID)
	if err != nil {
		return nil, err
	}
	return &blogv1.UnlikePostResponse{Post: post}, nil
}

func (b *BlogService) refreshedPost(ctx context.Context, postID, userID int32) (*blogv1.Post, error) {
	post, err := b.posts.GetByID(ctx, postID)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "get post: %v", err)
	}

	count, err := b.likes.Count(ctx, postID)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "likes count: %v", err)
	}
	likedByMe, err := b.likes.LikedByMe(ctx, postID, userID)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "liked by me: %v", err)
	}

	return toProtoPost(post, count, likedByMe), nil
}
