package model

import "time"

type URL struct {
	ID          uint   `gorm:"primaryKey"`
	OriginalURL string `gorm:"not null"`
	ShortCode   string `gorm:"uniqueIndex;not null"`
	Clicks      int64  `gorm:"default:0"`
	CreatedAt   time.Time
	ExpiredAt   *time.Time
}
