package repository

import (
	"context"
	"errors"

	"github.com/edo6661/backend-sharing-vision/internal/models"
	"gorm.io/gorm"
)

var (
	ErrNotFound            = errors.New("post not found")
	ErrDatabaseUnavailable = errors.New("database connection is unavailable")
)

type PostRepository interface {
	FindAll(ctx context.Context, limit, offset int, status string) ([]models.Post, int64, error)
	FindByID(ctx context.Context, id int) (*models.Post, error)
	Create(ctx context.Context, post *models.Post) error
	Update(ctx context.Context, post *models.Post) error
	Delete(ctx context.Context, id int) error
}

type gormPostRepository struct {
	db *gorm.DB
}

func NewPostRepository(db *gorm.DB) PostRepository {
	return &gormPostRepository{db: db}
}

func (r *gormPostRepository) FindAll(ctx context.Context, limit, offset int, status string) ([]models.Post, int64, error) {
	if r.db == nil {
		return nil, 0, ErrDatabaseUnavailable
	}

	query := r.db.WithContext(ctx).Model(&models.Post{})
	if status != "" {
		query = query.Where("Status = ?", status)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var posts []models.Post
	if err := query.Order("Id DESC").Limit(limit).Offset(offset).Find(&posts).Error; err != nil {
		return nil, 0, err
	}

	if posts == nil {
		posts = []models.Post{}
	}

	return posts, total, nil
}

func (r *gormPostRepository) FindByID(ctx context.Context, id int) (*models.Post, error) {
	if r.db == nil {
		return nil, ErrDatabaseUnavailable
	}

	var post models.Post
	if err := r.db.WithContext(ctx).Where("Id = ?", id).First(&post).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return &post, nil
}

func (r *gormPostRepository) Create(ctx context.Context, post *models.Post) error {
	if r.db == nil {
		return ErrDatabaseUnavailable
	}

	if err := r.db.WithContext(ctx).Create(post).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		return err
	}

	return nil
}

func (r *gormPostRepository) Update(ctx context.Context, post *models.Post) error {
	if r.db == nil {
		return ErrDatabaseUnavailable
	}

	var existing models.Post
	if err := r.db.WithContext(ctx).Where("Id = ?", post.ID).First(&existing).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		return err
	}

	updates := map[string]any{
		"Title":    post.Title,
		"Content":  post.Content,
		"Category": post.Category,
		"Status":   post.Status,
	}

	if err := r.db.WithContext(ctx).Model(&existing).Updates(updates).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		return err
	}

	return nil
}

func (r *gormPostRepository) Delete(ctx context.Context, id int) error {
	if r.db == nil {
		return ErrDatabaseUnavailable
	}

	var existing models.Post
	if err := r.db.WithContext(ctx).Where("Id = ?", id).First(&existing).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		return err
	}

	if err := r.db.WithContext(ctx).Where("Id = ?", id).Delete(&models.Post{}).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		return err
	}

	return nil
}
