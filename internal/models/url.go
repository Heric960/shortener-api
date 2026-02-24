package models

import "time"

type URL struct {
	ID        string `gorm:"primaryKey"`
	LongURL   string `gorm:"not null"`
	CreatedAt time.Time
}
