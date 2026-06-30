package posts

import (
	"context"
	"errors"
	"time"

	"github.com/maximrufed/blog-go/internal/models"
	"gorm.io/gorm"
)

var ErrPostNotFound = errors.New("post not found")

func (s *Store) List(ctx context.Context, limit, offset int32) ([]models.Post, error) {
	if limit <= 0 {
		limit = 10
	}

	var posts []models.Post
	err := s.db.WithContext(ctx).
		Preload("Author").
		Order("created_at ASC").
		Limit(int(limit)).
		Offset(int(offset)).
		Find(&posts).Error
	return posts, err
}

func (s *Store) GetByID(ctx context.Context, id int32) (models.Post, error) {
	var post models.Post
	err := s.db.WithContext(ctx).
		Preload("Author").
		First(&post, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return models.Post{}, ErrPostNotFound
	}
	return post, err
}

func (s *Store) Create(ctx context.Context, authorID int32, body string) (models.Post, error) {
	post := models.Post{
		AuthorID:  authorID,
		Body:      body,
		CreatedAt: time.Now(),
	}

	if err := s.db.WithContext(ctx).Create(&post).Error; err != nil {
		return models.Post{}, err
	}

	return s.GetByID(ctx, post.ID)
}

func (s *Store) Update(ctx context.Context, id, authorID int32, body string) (models.Post, error) {
	res := s.db.WithContext(ctx).
		Model(&models.Post{}).
		Where("id = ? AND author_id = ?", id, authorID).
		Update("body", body)
	if res.Error != nil {
		return models.Post{}, res.Error
	}
	return s.GetByID(ctx, id)
}

func (s *Store) Delete(ctx context.Context, id, authorID int32) error {
	res := s.db.WithContext(ctx).
		Where("id = ? AND author_id = ?", id, authorID).
		Delete(&models.Post{})
	if res.Error != nil {
		return res.Error
	}
	return nil
}
