package entity

import "time"

type URL struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement"` // Ini ID yang akan diconvert ke Base62
	LongURL   string    `gorm:"type:text;not null"`
	ShortCode string    `gorm:"type:varchar(20);uniqueIndex"`
	CreatedAt time.Time
}