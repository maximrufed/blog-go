package models

import "time"

type Author struct {
	ID       int32 `gorm:"primaryKey"`
	Nickname string
	PhotoUrl string
}

type Post struct {
	ID        int32 `gorm:"primaryKey"`
	AuthorID  int32
	Author    Author `gorm:"foreignKey:AuthorID"`
	Body      string
	CreatedAt time.Time
}
