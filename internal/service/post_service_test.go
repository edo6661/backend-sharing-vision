package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/edo6661/backend-sharing-vision/internal/models"
	"github.com/edo6661/backend-sharing-vision/internal/repository"
)

type mockPostRepository struct {
	posts  map[int]models.Post
	order  []int
	nextID int
}

func newMockPostRepository() *mockPostRepository {
	return &mockPostRepository{
		posts:  make(map[int]models.Post),
		order:  make([]int, 0),
		nextID: 1,
	}
}

func (m *mockPostRepository) FindAll(_ context.Context, limit, offset int, status string) ([]models.Post, int64, error) {
	filtered := make([]models.Post, 0)
	for i := len(m.order) - 1; i >= 0; i-- {
		id := m.order[i]
		post, exists := m.posts[id]
		if !exists {
			continue
		}
		if status != "" && post.Status != status {
			continue
		}
		filtered = append(filtered, post)
	}

	total := int64(len(filtered))
	if offset >= len(filtered) {
		return []models.Post{}, total, nil
	}

	end := offset + limit
	if end > len(filtered) {
		end = len(filtered)
	}

	return filtered[offset:end], total, nil
}

func (m *mockPostRepository) FindByID(_ context.Context, id int) (*models.Post, error) {
	post, exists := m.posts[id]
	if !exists {
		return nil, repository.ErrNotFound
	}
	copyPost := post
	return &copyPost, nil
}

func (m *mockPostRepository) Create(_ context.Context, post *models.Post) error {
	post.ID = m.nextID
	m.nextID++
	m.posts[post.ID] = *post
	m.order = append(m.order, post.ID)
	return nil
}

func (m *mockPostRepository) Update(_ context.Context, post *models.Post) error {
	if _, exists := m.posts[post.ID]; !exists {
		return repository.ErrNotFound
	}
	m.posts[post.ID] = *post
	return nil
}

func (m *mockPostRepository) Delete(_ context.Context, id int) error {
	if _, exists := m.posts[id]; !exists {
		return repository.ErrNotFound
	}
	delete(m.posts, id)
	return nil
}

func validRequest(status string) models.ArticleRequest {
	return models.ArticleRequest{
		Title:    strings.Repeat("A", 20),
		Content:  strings.Repeat("B", 200),
		Category: "Tech",
		Status:   status,
	}
}

func TestPostServiceCreateValidation(t *testing.T) {
	svc := NewPostService(newMockPostRepository())
	ctx := context.Background()

	t.Run("accepts all valid statuses", func(t *testing.T) {
		for _, status := range []string{"publish", "draft", "thrash"} {
			if err := svc.Create(ctx, validRequest(status)); err != nil {
				t.Fatalf("expected status %q to succeed, got error: %v", status, err)
			}
		}
	})

	t.Run("rejects invalid status spellings", func(t *testing.T) {
		for _, status := range []string{"", "trash", "Publish", "DRAFT", "archived"} {
			err := svc.Create(ctx, validRequest(status))
			var valErr *ValidationError
			if !errors.As(err, &valErr) {
				t.Fatalf("expected ValidationError for status %q, got: %v", status, err)
			}
			if _, ok := valErr.Fields["status"]; !ok {
				t.Fatalf("expected validation error on status field for %q, got: %+v", status, valErr.Fields)
			}
		}
	})

	t.Run("rejects short and empty fields", func(t *testing.T) {
		req := models.ArticleRequest{
			Title:    strings.Repeat("T", 19),
			Content:  strings.Repeat("C", 199),
			Category: "AB",
			Status:   "trash",
		}
		err := svc.Create(ctx, req)
		var valErr *ValidationError
		if !errors.As(err, &valErr) {
			t.Fatalf("expected ValidationError, got: %v", err)
		}
		for _, field := range []string{"title", "content", "category", "status"} {
			if _, ok := valErr.Fields[field]; !ok {
				t.Fatalf("expected validation error on %s, got: %+v", field, valErr.Fields)
			}
		}
	})

	t.Run("rejects title and category exceeding max length", func(t *testing.T) {
		req := models.ArticleRequest{
			Title:    strings.Repeat("T", 201),
			Content:  strings.Repeat("C", 200),
			Category: strings.Repeat("K", 101),
			Status:   "publish",
		}
		err := svc.Create(ctx, req)
		var valErr *ValidationError
		if !errors.As(err, &valErr) {
			t.Fatalf("expected ValidationError, got: %v", err)
		}
		if _, ok := valErr.Fields["title"]; !ok {
			t.Fatalf("expected title max length error, got: %+v", valErr.Fields)
		}
		if _, ok := valErr.Fields["category"]; !ok {
			t.Fatalf("expected category max length error, got: %+v", valErr.Fields)
		}
	})

	t.Run("counts runes rather than bytes", func(t *testing.T) {
		req := models.ArticleRequest{
			Title:    strings.Repeat("é", 20),
			Content:  strings.Repeat("é", 200),
			Category: strings.Repeat("é", 3),
			Status:   "draft",
		}
		if err := svc.Create(ctx, req); err != nil {
			t.Fatalf("expected valid multibyte rune lengths to pass, got: %v", err)
		}
	})
}

func TestPostServiceCRUDAndPagination(t *testing.T) {
	repo := newMockPostRepository()
	svc := NewPostService(repo)
	ctx := context.Background()

	_ = svc.Create(ctx, validRequest("publish"))
	_ = svc.Create(ctx, validRequest("draft"))
	_ = svc.Create(ctx, validRequest("thrash"))
	_ = svc.Create(ctx, validRequest("publish"))

	items, total, err := svc.List(ctx, 1, 0, "publish")
	if err != nil {
		t.Fatalf("unexpected error on List: %v", err)
	}
	if total != 2 {
		t.Fatalf("expected total 2 published articles, got %d", total)
	}
	if len(items) != 1 || items[0].ID != 4 {
		t.Fatalf("expected latest published article ID 4, got %+v", items)
	}

	emptyItems, emptyTotal, err := svc.List(ctx, 10, 50, "")
	if err != nil {
		t.Fatalf("unexpected error on empty page: %v", err)
	}
	if emptyItems == nil || len(emptyItems) != 0 || emptyTotal != 4 {
		t.Fatalf("expected non-nil empty slice with total 4, got len=%d total=%d nil=%v", len(emptyItems), emptyTotal, emptyItems == nil)
	}

	if _, _, err := svc.List(ctx, 0, 0, ""); err == nil {
		t.Fatal("expected error when limit <= 0")
	}
	if _, _, err := svc.List(ctx, 10, -1, ""); err == nil {
		t.Fatal("expected error when offset < 0")
	}
	if _, _, err := svc.List(ctx, 10, 0, "trash"); err == nil {
		t.Fatal("expected error when status query is invalid")
	}

	got, err := svc.GetByID(ctx, 2)
	if err != nil {
		t.Fatalf("unexpected error on GetByID: %v", err)
	}
	if got.Status != "draft" {
		t.Fatalf("expected draft status, got %q", got.Status)
	}

	if _, err := svc.GetByID(ctx, 999); !errors.Is(err, ErrPostNotFound) {
		t.Fatalf("expected ErrPostNotFound, got %v", err)
	}

	updateReq := validRequest("thrash")
	updateReq.Title = "Updated Article Title With Enough Length"
	if err := svc.Update(ctx, 2, updateReq); err != nil {
		t.Fatalf("unexpected error on Update: %v", err)
	}

	updated, err := svc.GetByID(ctx, 2)
	if err != nil {
		t.Fatalf("unexpected error getting updated post: %v", err)
	}
	if updated.Status != "thrash" || updated.Title != updateReq.Title {
		t.Fatalf("expected updated post fields, got %+v", updated)
	}

	if err := svc.Update(ctx, 999, updateReq); !errors.Is(err, ErrPostNotFound) {
		t.Fatalf("expected ErrPostNotFound on update, got %v", err)
	}

	if err := svc.Delete(ctx, 2); err != nil {
		t.Fatalf("unexpected error on Delete: %v", err)
	}
	if err := svc.Delete(ctx, 2); !errors.Is(err, ErrPostNotFound) {
		t.Fatalf("expected ErrPostNotFound on second delete, got %v", err)
	}
}
