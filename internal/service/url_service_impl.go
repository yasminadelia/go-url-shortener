package service

import (
	"context"
	"go-url-shortener/internal/entity"
	"go-url-shortener/internal/repository"
	"go-url-shortener/pkg/utils"
	"time"
)

type urlServiceImpl struct {
	repo repository.URLRepository
}

func NewURLService(repo repository.URLRepository) URLService {
	return &urlServiceImpl{
		repo: repo,
	}
}

func (s *urlServiceImpl) CreateShortURL(ctx context.Context, longURL string) (*entity.URL, error) {
	// 1. Simpan longURL ke database untuk mendapatkan auto-increment ID
	urlObj := &entity.URL{
		LongURL: longURL,
	}

	err := s.repo.Create(ctx, urlObj)
	if err != nil {
		return nil, err
	}

	// 2. Generate Short Code dari ID menggunakan Base62
	shortCode := utils.Encode(urlObj.ID)

	// 3. Update record dengan short code yang sudah dibuat
	err = s.repo.UpdateShortCode(ctx, urlObj.ID, shortCode)
	if err != nil {
		return nil, err
	}

	urlObj.ShortCode = shortCode

	//4. Simpan ke Redis Cache (opsional, bisa dioptimasi nanti)
	_ = s.repo.SetCache(ctx, shortCode, longURL, 24*time.Hour)

	return urlObj, nil
}

func (s *urlServiceImpl) GetLongURL(ctx context.Context, shortCode string) (string, error) {
	// 1. Cek di Redis Cache dulu
	cachedURL, err := s.repo.GetCache(ctx, shortCode)
	if err == nil && cachedURL != "" {
		return cachedURL, nil
	}
	
	// 2. Jika tidak ada di cache, ambil dari database
	urlObj, err := s.repo.GetByShortCode(ctx, shortCode)
	if err != nil {
		return "", err
	}

	// 3. Simpan ke Redis Cache untuk akses berikutnya
	_ = s.repo.SetCache(ctx, shortCode, urlObj.LongURL, 24*time.Hour)

	return urlObj.LongURL, nil
}