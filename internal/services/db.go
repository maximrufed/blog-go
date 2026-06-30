package posts

import (
	"fmt"
	"log"
	"time"

	"github.com/maximrufed/blog-go/internal/config"
	"github.com/maximrufed/blog-go/internal/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Store struct {
	db *gorm.DB
}

func Connect(cfg *config.Config) (*Store, error) {
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s TimeZone=UTC", cfg.DB_HOST, cfg.DB_PORT, cfg.DB_USER, cfg.DB_PASSWORD, cfg.DB_NAME)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	// Автомиграция
	if err := db.AutoMigrate(&models.Author{}, &models.Post{}); err != nil {
		return nil, fmt.Errorf("automigrate: %v", err)
	}

	// Временное наполнение данными (Авторами)
	if err := fillWithData(db); err != nil {
		return nil, fmt.Errorf("fill in with data: %v", err)
	}

	return &Store{db: db}, nil
}

func fillWithData(db *gorm.DB) error {
	var count int64
	if err := db.Model(&models.Author{}).Count(&count).Error; err != nil {
		return err
	}

	if count > 0 {
		return nil
	}

	authors := []models.Author{
		{Nickname: "Holmes", PhotoUrl: "url..."},
		{Nickname: "Vatson", PhotoUrl: "url.2."},
		{Nickname: "Dyson", PhotoUrl: "url.3."},
	}

	if err := db.Create(&authors).Error; err != nil {
		return err
	}
	log.Println("Authors added to empty db")

	posts := []models.Post{
		{AuthorID: 1, Body: "Cats are black", CreatedAt: time.Now()},
		{AuthorID: 2, Body: "Cats are grey", CreatedAt: time.Now().Add(100 * time.Second)},
		{AuthorID: 2, Body: "Cats are white", CreatedAt: time.Now().Add(200 * time.Second)},
	}

	if err := db.Create(&posts).Error; err != nil {
		return err
	}

	log.Println("Posts added to empty db")
	return nil
}
