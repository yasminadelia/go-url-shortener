package service

import (
	"context"
	"go-url-shortener/internal/entity"
)

type URLService interface {
	CreateShortURL(ctx context.Context, longURL string) (*entity.URL, error)
	GetLongURL(ctx context.Context, shortCode string) (string, error)
}