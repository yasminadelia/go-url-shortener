package repository

import (
	"context"
	"go-url-shortener/internal/entity"
	"time"
)

type URLRepository interface {
	Create(ctx context.Context, url *entity.URL) error
	GetByID(ctx context.Context, id uint64) (*entity.URL, error)
	GetByShortCode(ctx context.Context, code string) (*entity.URL, error)
	UpdateShortCode(ctx context.Context, id uint64, code string) error
	
	// Redis Methods
	SetCache(ctx context.Context, code string, longURL string, expiration time.Duration) error
	GetCache(ctx context.Context, code string) (string, error)
}