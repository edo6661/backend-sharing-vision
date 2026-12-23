package service

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/edo6661/backend-sharing-vision/internal/models"
	"github.com/edo6661/backend-sharing-vision/internal/repository"
)

const (
	StatusPublish = "publish"
	StatusDraft   = "draft"
	StatusThrash  = "thrash"

	minTitleLength    = 20
	maxTitleLength    = 200
	minContentLength  = 200
	minCategoryLength = 3
	maxCategoryLength = 100
)

var (
	ErrPostNotFound        = repository.ErrNotFound
	ErrDatabaseUnavailable = repository.ErrDatabaseUnavailable
)

type ValidationError struct {
	Fields map[string]string
}

func (e *ValidationError) Error() string {
	return "validation failed"
}

type PostService interface {
	Create(ctx context.Context, req models.ArticleRequest) error
	List(ctx context.Context, limit, offset int, status string) ([]models.ArticleResponse, int64, error)
	GetByID(ctx context.Context, id int) (*models.ArticleResponse, error)
	Update(ctx context.Context, id int, req models.ArticleRequest) error
	Delete(ctx context.Context, id int) error
}

type postService struct {
	repo repository.PostRepository
}

func NewPostService(repo repository.PostRepository) PostService {
	return &postService{repo: repo}
}

func (s *postService) Create(ctx context.Context, req models.ArticleRequest) error {
	normalized, fields := validateArticleRequest(req)
	if len(fields) > 0 {
		return &ValidationError{Fields: fields}
	}

	post := &models.Post{
		Title:    normalized.Title,
		Content:  normalized.Content,
		Category: normalized.Category,
		Status:   normalized.Status,
	}

	return s.repo.Create(ctx, post)
}

func (s *postService) List(ctx context.Context, limit, offset int, status string) ([]models.ArticleResponse, int64, error) {
	fields := make(map[string]string)
	if limit <= 0 {
		fields["limit"] = "limit must be greater than 0"
	}
	if offset < 0 {
		fields["offset"] = "offset must be greater than or equal to 0"
	}
	if status != "" && !isValidStatus(status) {
		fields["status"] = "status must be one of: publish, draft, thrash"
	}
	if len(fields) > 0 {
		return nil, 0, &ValidationError{Fields: fields}
	}

	posts, total, err := s.repo.FindAll(ctx, limit, offset, status)
	if err != nil {
		return nil, 0, err
	}

	responses := make([]models.ArticleResponse, 0, len(posts))
	for _, post := range posts {
		responses = append(responses, models.ToArticleResponse(post))
	}

	return responses, total, nil
}

func (s *postService) GetByID(ctx context.Context, id int) (*models.ArticleResponse, error) {
	post, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrPostNotFound
		}
		return nil, err
	}

	response := models.ToArticleResponse(*post)
	return &response, nil
}

func (s *postService) Update(ctx context.Context, id int, req models.ArticleRequest) error {
	normalized, fields := validateArticleRequest(req)
	if len(fields) > 0 {
		return &ValidationError{Fields: fields}
	}

	existing, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrPostNotFound
		}
		return err
	}

	existing.Title = normalized.Title
	existing.Content = normalized.Content
	existing.Category = normalized.Category
	existing.Status = normalized.Status

	if err := s.repo.Update(ctx, existing); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrPostNotFound
		}
		return err
	}

	return nil
}

func (s *postService) Delete(ctx context.Context, id int) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrPostNotFound
		}
		return err
	}

	return nil
}

func validateArticleRequest(req models.ArticleRequest) (models.ArticleRequest, map[string]string) {
	fields := make(map[string]string)

	title := strings.TrimSpace(req.Title)
	content := strings.TrimSpace(req.Content)
	category := strings.TrimSpace(req.Category)
	status := req.Status

	titleLen := utf8.RuneCountInString(title)
	if titleLen == 0 {
		fields["title"] = "title is required"
	} else if titleLen < minTitleLength {
		fields["title"] = "title must be at least 20 characters"
	} else if titleLen > maxTitleLength {
		fields["title"] = "title must be at most 200 characters"
	}

	contentLen := utf8.RuneCountInString(content)
	if contentLen == 0 {
		fields["content"] = "content is required"
	} else if contentLen < minContentLength {
		fields["content"] = "content must be at least 200 characters"
	}

	categoryLen := utf8.RuneCountInString(category)
	if categoryLen == 0 {
		fields["category"] = "category is required"
	} else if categoryLen < minCategoryLength {
		fields["category"] = "category must be at least 3 characters"
	} else if categoryLen > maxCategoryLength {
		fields["category"] = "category must be at most 100 characters"
	}

	if strings.TrimSpace(status) == "" {
		fields["status"] = "status is required"
	} else if !isValidStatus(status) {
		fields["status"] = "status must be one of: publish, draft, thrash"
	}

	return models.ArticleRequest{
		Title:    title,
		Content:  content,
		Category: category,
		Status:   status,
	}, fields
}

func isValidStatus(status string) bool {
	return status == StatusPublish || status == StatusDraft || status == StatusThrash
}
