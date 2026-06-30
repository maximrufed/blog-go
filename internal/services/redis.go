package posts

import (
	"context"
	"fmt"

	"github.com/maximrufed/blog-go/internal/config"
	"github.com/redis/go-redis/v9"
)

type Likes struct {
	rdb *redis.Client
}

func ConnectRedis(cfg *config.Config) (*Likes, error) {
	rdb := redis.NewClient(&redis.Options{Addr: cfg.REDIS_ADDR})

	if err := rdb.Ping(context.Background()).Err(); err != nil {
		return nil, fmt.Errorf("redis ping: %w", err)
	}

	return &Likes{rdb: rdb}, nil
}

func likesKey(postID int32) string {
	return fmt.Sprintf("post:%d:likes", postID)
}

func (l *Likes) Like(ctx context.Context, postID, userID int32) error {
	return l.rdb.SAdd(ctx, likesKey(postID), userID).Err()
}

func (l *Likes) Unlike(ctx context.Context, postID, userID int32) error {
	return l.rdb.SRem(ctx, likesKey(postID), userID).Err()
}

func (l *Likes) Count(ctx context.Context, postID int32) (int64, error) {
	return l.rdb.SCard(ctx, likesKey(postID)).Result()
}

func (l *Likes) LikedByMe(ctx context.Context, postID, userID int32) (bool, error) {
	return l.rdb.SIsMember(ctx, likesKey(postID), userID).Result()
}

// Используем пайплайн чтобы выполнить запрос быстро за 1 проход
func (l *Likes) Stats(ctx context.Context, postIDs []int32, userID int32) (counts map[int32]int64, liked map[int32]bool, err error) {
	counts = make(map[int32]int64, len(postIDs))
	liked = make(map[int32]bool, len(postIDs))
	if len(postIDs) == 0 {
		return counts, liked, nil
	}

	pipe := l.rdb.Pipeline()

	countCmds := make(map[int32]*redis.IntCmd, len(postIDs))
	likedCmds := make(map[int32]*redis.BoolCmd, len(postIDs))

	for _, id := range postIDs {
		key := likesKey(id)
		countCmds[id] = pipe.SCard(ctx, key)
		if userID > 0 {
			likedCmds[id] = pipe.SIsMember(ctx, key, userID)
		}
	}

	if _, err := pipe.Exec(ctx); err != nil && err != redis.Nil {
		return nil, nil, err
	}

	for _, id := range postIDs {
		counts[id] = countCmds[id].Val()
		if cmd, ok := likedCmds[id]; ok {
			liked[id] = cmd.Val()
		}
	}

	return counts, liked, nil
}

func (l *Likes) LikedFlags(ctx context.Context, postIDs []int32, userID int32) (map[int32]bool, error) {
	liked := make(map[int32]bool, len(postIDs))
	if len(postIDs) == 0 || userID <= 0 {
		return liked, nil
	}

	pipe := l.rdb.Pipeline()
	cmds := make(map[int32]*redis.BoolCmd, len(postIDs))
	for _, id := range postIDs {
		cmds[id] = pipe.SIsMember(ctx, likesKey(id), userID)
	}

	if _, err := pipe.Exec(ctx); err != nil && err != redis.Nil {
		return nil, err
	}

	for _, id := range postIDs {
		liked[id] = cmds[id].Val()
	}

	return liked, nil
}
