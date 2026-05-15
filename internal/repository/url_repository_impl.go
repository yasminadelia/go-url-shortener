package repository

import (
	"context"
	"go-url-shortener/internal/entity"
	"time"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type urlRepositoryImpl struct {
	db    *gorm.DB
	redis *redis.Client
}

func NewURLRepository(db *gorm.DB, redis *redis.Client) URLRepository {
	return &urlRepositoryImpl{
		db:    db,
		redis: redis,
	}
}

func (r *urlRepositoryImpl) Create(ctx context.Context, url *entity.URL) error {
	return r.db.WithContext(ctx).Create(url).Error
}

func (r *urlRepositoryImpl) GetByID(ctx context.Context, id uint64) (*entity.URL, error) {
	var url entity.URL
	err := r.db.WithContext(ctx).First(&url, id).Error
	return &url, err
}

func (r *urlRepositoryImpl) GetByShortCode(ctx context.Context, code string) (*entity.URL, error) {
	var url entity.URL
	err := r.db.WithContext(ctx).Where("short_code = ?", code).First(&url).Error
	return &url, err
}

func (r *urlRepositoryImpl) UpdateShortCode(ctx context.Context, id uint64, code string) error {
	return r.db.WithContext(ctx).Model(&entity.URL{}).Where("id = ?", id).Update("short_code", code).Error
}

// --- REDIS IMPLEMENTATION ---

func (r *urlRepositoryImpl) SetCache(ctx context.Context, code string, longURL string, expiration time.Duration) error {
	return r.redis.Set(ctx, code, longURL, expiration).Err()
}

func (r *urlRepositoryImpl) GetCache(ctx context.Context, code string) (string, error) {
	return r.redis.Get(ctx, code).Result()
}