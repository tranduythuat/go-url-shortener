package repository

import (
	"fmt"

	"github.com/tranduythuat/go-url-shortener/internal/modules/url/model"
	"gorm.io/gorm"
)

type URLRepository interface {
	TestRepository() string
	Create(url *model.URL) error
	FindByCode(code string) (*model.URL, error)
	IncrementClicks(id uint)
}

type urlRepository struct {
	db *gorm.DB
}

func NewURLRepository(db *gorm.DB) URLRepository {
	return &urlRepository{
		db: db,
	}
}

func (r *urlRepository) Create(url *model.URL) error {
	return r.db.Create(url).Error
}

func (r *urlRepository) FindByCode(code string) (*model.URL, error) {
	var url model.URL
	err := r.db.Where("short_code = ?", code).First(&url).Error
	if err != nil {
		return nil, err
	}
	return &url, err
}

func (r *urlRepository) TestRepository() string {
	fmt.Println("Repository layer reached")
	return "data-from-repository"
}

func (r *urlRepository) IncrementClicks(id uint) {
	r.db.Model(&model.URL{}).
		Where("id = ?", id).
		UpdateColumn("clicks", gorm.Expr("clicks + ?", 1))
}
