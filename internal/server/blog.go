package server

import (
	"context"
	"time"

	blogv1 "github.com/maximrufed/blog-go/api/blog/v1"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

var authors = []*blogv1.Author{
	{
		Id:       1,
		Nickname: "Holmes",
		PhotoUrl: "url...",
	}, {
		Id:       2,
		Nickname: "Vatson",
		PhotoUrl: "url2...",
	},
}

var posts = []*blogv1.Post{
	{
		Id:        1,
		Body:      "Cats are black",
		Author:    authors[0],
		CreatedAt: timestamppb.New(time.Now()),
	}, {
		Id:        3,
		Body:      "Cats are grey",
		Author:    authors[1],
		CreatedAt: timestamppb.New(time.Now().Add(100 * time.Second)),
	},
}

type BlogService struct {
	blogv1.BlogServiceServer
}

func (b *BlogService) ListPosts(context.Context, *blogv1.ListPostsRequest) (*blogv1.ListPostsResponse, error) {
	return &blogv1.ListPostsResponse{
		Posts: posts,
	}, nil
}

func (b *BlogService) CreatePost(context.Context, *blogv1.CreatePostRequest) (*blogv1.CreatePostResponse, error) {
	return &blogv1.CreatePostResponse{
		Post: posts[0],
	}, nil
}

func (b *BlogService) EditPost(context.Context, *blogv1.EditPostRequest) (*blogv1.EditPostResponse, error) {
	return &blogv1.EditPostResponse{
		Post: posts[0],
	}, nil
}

func (b *BlogService) DeletePost(context.Context, *blogv1.DeletePostRequest) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

func (b *BlogService) LikePost(context.Context, *blogv1.LikePostRequest) (*blogv1.LikePostResponse, error) {
	return &blogv1.LikePostResponse{
		Post: posts[0],
	}, nil
}

func (b *BlogService) UnlikePost(context.Context, *blogv1.UnlikePostRequest) (*blogv1.UnlikePostResponse, error) {
	return &blogv1.UnlikePostResponse{
		Post: posts[0],
	}, nil
}
