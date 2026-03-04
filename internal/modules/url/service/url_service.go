package service

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/tranduythuat/go-url-shortener/internal/modules/url/model"
	"github.com/tranduythuat/go-url-shortener/internal/modules/url/repository"
	"github.com/tranduythuat/go-url-shortener/pkg/utils"
)

// type URLService interface {
// 	TestService() string
// 	Shorten(original string) (string, error)
// 	Redirect(code string) (string, error)
// }

type URLService struct {
	repo repository.URLRepository
	rdb  *redis.Client
}

func NewURLService(repo repository.URLRepository, rdb *redis.Client) *URLService {
	return &URLService{
		repo: repo,
		rdb:  rdb,
	}
}

func (s *URLService) Shorten(original string) (string, error) {
	code := utils.GenerateShortCode(6)

	url := &model.URL{
		OriginalURL: original,
		ShortCode:   code,
	}

	fmt.Println("Service 22222 layer reached", url)

	err := s.repo.Create(url)
	if err != nil {
		return "", err
	}

	return code, nil
}

func (s *URLService) Redirect(ctx context.Context, code string) (string, error) {
	// 1️⃣ Check Redis
	val, err := s.rdb.Get(ctx, code).Result()
	if err == nil {
		return val, nil
	}
	if err != redis.Nil {
		return "", err
	}

	fmt.Println("Service 12378we87e88e8e8")
	url, err := s.repo.FindByCode(code)
	if err != nil {
		return "", err
	}

	err = s.rdb.Set(ctx, code, url.OriginalURL, time.Hour).Err()
	if err != nil {
		log.Println("Redis set failed:", err)
	}

	go s.repo.IncrementClicks(url.ID)

	return url.OriginalURL, nil
}

func (s *URLService) TestService() string {
	fmt.Println("Service layer reached")
	return s.repo.TestRepository()
}
