package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/edo6661/backend-sharing-vision/internal/config"
	"github.com/edo6661/backend-sharing-vision/internal/handler"
	"github.com/edo6661/backend-sharing-vision/internal/models"
	"github.com/edo6661/backend-sharing-vision/internal/repository"
	"github.com/edo6661/backend-sharing-vision/internal/router"
	"github.com/edo6661/backend-sharing-vision/internal/service"
	"github.com/gin-gonic/gin"
)

type memoryPostRepo struct {
	posts  map[int]models.Post
	order  []int
	nextID int
}

func newMemoryPostRepo() *memoryPostRepo {
	return &memoryPostRepo{
		posts:  make(map[int]models.Post),
		order:  make([]int, 0),
		nextID: 1,
	}
}

func (m *memoryPostRepo) FindAll(_ context.Context, limit, offset int, status string) ([]models.Post, int64, error) {
	filtered := make([]models.Post, 0)
	for i := len(m.order) - 1; i >= 0; i-- {
		post, exists := m.posts[m.order[i]]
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

func (m *memoryPostRepo) FindByID(_ context.Context, id int) (*models.Post, error) {
	post, exists := m.posts[id]
	if !exists {
		return nil, repository.ErrNotFound
	}
	copyPost := post
	return &copyPost, nil
}

func (m *memoryPostRepo) Create(_ context.Context, post *models.Post) error {
	post.ID = m.nextID
	m.nextID++
	m.posts[post.ID] = *post
	m.order = append(m.order, post.ID)
	return nil
}

func (m *memoryPostRepo) Update(_ context.Context, post *models.Post) error {
	if _, exists := m.posts[post.ID]; !exists {
		return repository.ErrNotFound
	}
	m.posts[post.ID] = *post
	return nil
}

func (m *memoryPostRepo) Delete(_ context.Context, id int) error {
	if _, exists := m.posts[id]; !exists {
		return repository.ErrNotFound
	}
	delete(m.posts, id)
	return nil
}

func setupTestRouter() (*gin.Engine, *memoryPostRepo) {
	gin.SetMode(gin.TestMode)
	repo := newMemoryPostRepo()
	svc := service.NewPostService(repo)
	h := handler.NewPostHandler(svc)
	cfg := &config.Config{
		CORSAllowedOrigins: "http://localhost:5173, https://article.edawg.my.id",
	}
	return router.New(cfg, nil, h), repo
}

func makePayload(title, content, category, status string) []byte {
	body, _ := json.Marshal(models.ArticleRequest{
		Title:    title,
		Content:  content,
		Category: category,
		Status:   status,
	})
	return body
}

func TestArticleEndpointsEndToEnd(t *testing.T) {
	engine, _ := setupTestRouter()

	validTitle := "Building Resilient APIs with Go and Gin"
	validContent := strings.Repeat("Go provides fast compilation, strong typing, and straightforward concurrency primitives for web services. ", 3)

	t.Run("POST /article/ creates article directly without redirect", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/article/", bytes.NewReader(makePayload(validTitle, validContent, "Engineering", "publish")))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()

		engine.ServeHTTP(rec, req)

		if rec.Code != http.StatusCreated {
			t.Fatalf("expected status 201, got %d (%s)", rec.Code, rec.Body.String())
		}
		if strings.TrimSpace(rec.Body.String()) != "{}" {
			t.Fatalf("expected empty JSON object {}, got %s", rec.Body.String())
		}
	})

	t.Run("POST /article/ rejects invalid validation and trash spelling", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/article/", bytes.NewReader(makePayload("Short", "Too short", "IT", "trash")))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()

		engine.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected status 400, got %d (%s)", rec.Code, rec.Body.String())
		}

		var body struct {
			Error  string            `json:"error"`
			Errors map[string]string `json:"errors"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("failed to parse error response: %v", err)
		}
		for _, key := range []string{"title", "content", "category", "status"} {
			if _, ok := body.Errors[key]; !ok {
				t.Fatalf("expected field error %s, got %+v", key, body.Errors)
			}
		}
	})

	t.Run("GET /article/:limit/:offset returns array, X-Total-Count, and supports status filter", func(t *testing.T) {
		reqDraft := httptest.NewRequest(http.MethodPost, "/article/", bytes.NewReader(makePayload("Drafting Architecture Notes for Services", validContent, "Architecture", "draft")))
		reqDraft.Header.Set("Content-Type", "application/json")
		recDraft := httptest.NewRecorder()
		engine.ServeHTTP(recDraft, reqDraft)
		if recDraft.Code != http.StatusCreated {
			t.Fatalf("expected 201 for draft, got %d", recDraft.Code)
		}

		req := httptest.NewRequest(http.MethodGet, "/article/10/0?status=publish", nil)
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", rec.Code)
		}
		if rec.Header().Get("X-Total-Count") != "1" {
			t.Fatalf("expected X-Total-Count 1, got %q", rec.Header().Get("X-Total-Count"))
		}

		var items []models.ArticleResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &items); err != nil {
			t.Fatalf("failed to decode list response: %v", err)
		}
		if len(items) != 1 || items[0].Status != "publish" {
			t.Fatalf("expected 1 published article, got %+v", items)
		}

		emptyReq := httptest.NewRequest(http.MethodGet, "/article/10/0?status=thrash", nil)
		emptyRec := httptest.NewRecorder()
		engine.ServeHTTP(emptyRec, emptyReq)
		if emptyRec.Code != http.StatusOK {
			t.Fatalf("expected 200 on empty thrash filter, got %d", emptyRec.Code)
		}
		if strings.TrimSpace(emptyRec.Body.String()) != "[]" {
			t.Fatalf("expected [] when no items match, got %s", emptyRec.Body.String())
		}
	})

	t.Run("GET /article/:limit/:offset validates limit, offset, and status query", func(t *testing.T) {
		for _, url := range []string{"/article/0/0", "/article/10/-1", "/article/abc/0", "/article/10/0?status=trash"} {
			req := httptest.NewRequest(http.MethodGet, url, nil)
			rec := httptest.NewRecorder()
			engine.ServeHTTP(rec, req)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("expected 400 for %s, got %d", url, rec.Code)
			}
		}
	})

	t.Run("GET /article/:id returns article or 404", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/article/1", nil)
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", rec.Code)
		}
		var item models.ArticleResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &item); err != nil {
			t.Fatalf("failed to decode article: %v", err)
		}
		if item.ID != 1 || item.Title != validTitle {
			t.Fatalf("unexpected article payload: %+v", item)
		}

		missingReq := httptest.NewRequest(http.MethodGet, "/article/999", nil)
		missingRec := httptest.NewRecorder()
		engine.ServeHTTP(missingRec, missingReq)
		if missingRec.Code != http.StatusNotFound {
			t.Fatalf("expected 404, got %d", missingRec.Code)
		}
	})

	t.Run("PUT, PATCH, POST /article/:id update article and handle 400/404", func(t *testing.T) {
		for _, method := range []string{http.MethodPut, http.MethodPatch, http.MethodPost} {
			payload := makePayload("Updated Article Title Over Twenty Chars", validContent, "Backend", "thrash")
			req := httptest.NewRequest(method, "/article/1", bytes.NewReader(payload))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			engine.ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("%s /article/1 expected 200, got %d (%s)", method, rec.Code, rec.Body.String())
			}
			if strings.TrimSpace(rec.Body.String()) != "{}" {
				t.Fatalf("%s /article/1 expected {}, got %s", method, rec.Body.String())
			}
		}

		invalidReq := httptest.NewRequest(http.MethodPut, "/article/1", bytes.NewReader(makePayload("Short", validContent, "Backend", "publish")))
		invalidReq.Header.Set("Content-Type", "application/json")
		invalidRec := httptest.NewRecorder()
		engine.ServeHTTP(invalidRec, invalidReq)
		if invalidRec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 on invalid update, got %d", invalidRec.Code)
		}

		notFoundReq := httptest.NewRequest(http.MethodPatch, "/article/999", bytes.NewReader(makePayload(validTitle, validContent, "Backend", "draft")))
		notFoundReq.Header.Set("Content-Type", "application/json")
		notFoundRec := httptest.NewRecorder()
		engine.ServeHTTP(notFoundRec, notFoundReq)
		if notFoundRec.Code != http.StatusNotFound {
			t.Fatalf("expected 404 on missing article update, got %d", notFoundRec.Code)
		}
	})

	t.Run("DELETE /article/:id deletes article and returns 404 when missing", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodDelete, "/article/1", nil)
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200 on delete, got %d", rec.Code)
		}
		if strings.TrimSpace(rec.Body.String()) != "{}" {
			t.Fatalf("expected {} on delete, got %s", rec.Body.String())
		}

		secondReq := httptest.NewRequest(http.MethodDelete, "/article/1", nil)
		secondRec := httptest.NewRecorder()
		engine.ServeHTTP(secondRec, secondReq)
		if secondRec.Code != http.StatusNotFound {
			t.Fatalf("expected 404 on missing delete, got %d", secondRec.Code)
		}
	})
}

func TestCORSMiddleware(t *testing.T) {
	engine, _ := setupTestRouter()

	req := httptest.NewRequest(http.MethodOptions, "/article/", nil)
	req.Header.Set("Origin", "https://article.edawg.my.id")
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected 204 on preflight OPTIONS, got %d", rec.Code)
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "https://article.edawg.my.id" {
		t.Fatalf("expected matched origin header, got %q", got)
	}
	if got := rec.Header().Get("Access-Control-Expose-Headers"); got != "X-Total-Count" {
		t.Fatalf("expected exposed X-Total-Count header, got %q", got)
	}
	if got := rec.Header().Get("Access-Control-Allow-Methods"); !strings.Contains(got, "PATCH") || !strings.Contains(got, "DELETE") {
		t.Fatalf("expected allowed methods to include PATCH and DELETE, got %q", got)
	}

	disallowedReq := httptest.NewRequest(http.MethodGet, "/article/10/0", nil)
	disallowedReq.Header.Set("Origin", "https://unauthorized.example.com")
	disallowedRec := httptest.NewRecorder()
	engine.ServeHTTP(disallowedRec, disallowedReq)

	if got := disallowedRec.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("expected empty Access-Control-Allow-Origin for unlisted origin, got %q", got)
	}
}
