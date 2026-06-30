package posts

import (
	"context"
	"encoding/json"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	homeKey = "cache:posts:home"
	homeTTL = 10 * time.Second
)

type CachedPost struct {
	ID         int32     `json:"id"`
	Body       string    `json:"body"`
	CreatedAt  time.Time `json:"created_at"`
	AuthorID   int32     `json:"author_id"`
	Nickname   string    `json:"nickname"`
	PhotoUrl   string    `json:"photo_url"`
	LikesCount int64     `json:"likes_count"`
}

// GetHome возвращает закэшированную главную страницу. Второй результат — признак
// попадания в кэш (false при промахе redis.Nil).
func (l *Likes) GetHome(ctx context.Context) ([]CachedPost, bool, error) {
	raw, err := l.rdb.Get(ctx, homeKey).Bytes()
	if err == redis.Nil {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}

	var posts []CachedPost
	if err := json.Unmarshal(raw, &posts); err != nil {
		return nil, false, err
	}
	return posts, true, nil
}

// SetHome сохраняет главную страницу в кэш с TTL 10s (инвалидация по истечении).
func (l *Likes) SetHome(ctx context.Context, posts []CachedPost) error {
	raw, err := json.Marshal(posts)
	if err != nil {
		return err
	}
	return l.rdb.Set(ctx, homeKey, raw, homeTTL).Err()
}
