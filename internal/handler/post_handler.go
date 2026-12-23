package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/edo6661/backend-sharing-vision/internal/models"
	"github.com/edo6661/backend-sharing-vision/internal/service"
	"github.com/gin-gonic/gin"
)

type PostHandler struct {
	svc service.PostService
}

func NewPostHandler(svc service.PostService) *PostHandler {
	return &PostHandler{svc: svc}
}

func (h *PostHandler) Create(c *gin.Context) {
	var req models.ArticleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body."})
		return
	}

	if err := h.svc.Create(c.Request.Context(), req); err != nil {
		handleServiceError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{})
}

func (h *PostHandler) List(c *gin.Context) {
	fields := make(map[string]string)

	limitParam := c.Param("limit")
	if limitParam == "" {
		limitParam = c.Param("id")
	}

	limit, err := strconv.Atoi(limitParam)
	if err != nil {
		fields["limit"] = "Limit must be a valid integer."
	} else if limit <= 0 {
		fields["limit"] = "Limit must be greater than 0."
	}

	offset, err := strconv.Atoi(c.Param("offset"))
	if err != nil {
		fields["offset"] = "Offset must be a valid integer."
	} else if offset < 0 {
		fields["offset"] = "Offset must be 0 or greater."
	}

	if len(fields) > 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":  "Validation failed.",
			"errors": fields,
		})
		return
	}

	status := c.Query("status")
	items, total, err := h.svc.List(c.Request.Context(), limit, offset, status)
	if err != nil {
		handleServiceError(c, err)
		return
	}

	if items == nil {
		items = []models.ArticleResponse{}
	}

	c.Header("X-Total-Count", strconv.FormatInt(total, 10))
	c.JSON(http.StatusOK, items)
}

func (h *PostHandler) GetByID(c *gin.Context) {
	id, ok := parsePositiveID(c)
	if !ok {
		return
	}

	item, err := h.svc.GetByID(c.Request.Context(), id)
	if err != nil {
		handleServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, item)
}

func (h *PostHandler) Update(c *gin.Context) {
	id, ok := parsePositiveID(c)
	if !ok {
		return
	}

	var req models.ArticleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body."})
		return
	}

	if err := h.svc.Update(c.Request.Context(), id, req); err != nil {
		handleServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{})
}

func (h *PostHandler) Delete(c *gin.Context) {
	id, ok := parsePositiveID(c)
	if !ok {
		return
	}

	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		handleServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{})
}

func parsePositiveID(c *gin.Context) (int, bool) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Validation failed.",
			"errors": gin.H{
				"id": "Invalid article ID.",
			},
		})
		return 0, false
	}
	return id, true
}

func handleServiceError(c *gin.Context, err error) {
	var valErr *service.ValidationError
	if errors.As(err, &valErr) {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":  "Validation failed.",
			"errors": valErr.Fields,
		})
		return
	}

	if errors.Is(err, service.ErrPostNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Article not found."})
		return
	}

	if errors.Is(err, service.ErrDatabaseUnavailable) {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Database is currently unavailable."})
		return
	}

	c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error."})
}
